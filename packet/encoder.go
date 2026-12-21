package packet

import (
	"bytes"
	"fmt"
	"io"
	"slices"

	"github.com/helix-bedrock/protocol/internal"
)

const maxPooledEncoderBufferCap = 1 << 20

// Encoder handles the encoding of Minecraft packets that are sent to an io.Writer. The packets are compressed
// and optionally encoded before they are sent to the io.Writer.
type Encoder struct {
	w io.Writer

	// header holds the batch header that should be present at the beginning on each produced packet data
	// held in a single batch packet.
	header               []byte
	compressionThreshold int
	compression          Compression
	legacyCompression    bool
	encrypt              Encryption
	// disableEncryption indicates whether to prevent encryption from being enabled
	// even if it is requested on handshake during login.
	disableEncryption bool
}

// NewEncoder returns a new Encoder for the io.Writer passed. Each final packet produced by the Encoder is
// sent with a single call to io.Writer.Write().
func NewEncoder(w io.Writer) *Encoder {
	var batch []byte
	if b, ok := w.(BatchHeaderer); ok {
		batch = b.BatchHeader()
	} else {
		batch = []byte{header}
	}
	var disableEncryption bool
	if d, ok := w.(EncryptionDisabler); ok {
		disableEncryption = d.DisableEncryption()
	}
	return &Encoder{
		w:                 w,
		header:            batch,
		disableEncryption: disableEncryption,
	}
}

// EnableEncryption enables encryption for the Encoder using the secret key bytes passed. Each packet sent
// after encryption is enabled will be encrypted.
func (encoder *Encoder) EnableEncryption(keyBytes [32]byte) {
	if encoder.disableEncryption {
		return
	}
	encoder.encrypt = NewCTREncryption(keyBytes)
}

// EnableEncryptionWith enables encryption using a protocol-specific encryption implementation.
func (encoder *Encoder) EnableEncryptionWith(encryption Encryption) {
	if encoder.disableEncryption {
		return
	}
	encoder.encrypt = encryption
}

// EnableCompression enables compression for the Encoder.
func (encoder *Encoder) EnableCompression(compression Compression, threshold int) {
	encoder.compression = compression
	encoder.compressionThreshold = threshold
	encoder.legacyCompression = false
}

// EnableLegacyCompression enables the pre-NetworkSettings batch format used
// by RakNet v10 clients. Every batch is compressed and no algorithm byte is
// prefixed after the batch header.
func (encoder *Encoder) EnableLegacyCompression(compression Compression) {
	encoder.compression = compression
	encoder.compressionThreshold = 0
	encoder.legacyCompression = true
}

// Encode encodes the packets passed. It writes all of them as a single packet which is  compressed and
// optionally encrypted.
func (encoder *Encoder) Encode(packets [][]byte) error {
	return encoder.encode(packets, nil)
}

// EncodeBatch is Encode for a batch body already built: each packet prefixed with its
// length as a varuint32 (AppendBatchPacket), back to back. A body that is compressed is
// read in place, with no copy.
func (encoder *Encoder) EncodeBatch(body []byte) error {
	return encoder.encode(nil, body)
}

// AppendBatchPacket appends packet to a batch body for EncodeBatch: its length as a
// varuint32, then the packet.
func AppendBatchPacket(body, packet []byte) []byte {
	var l [5]byte
	body = append(body, l[:putVaruint32(&l, uint32(len(packet)))]...) //nolint:gosec // packets are far below 4 GB
	return append(body, packet...)
}

// encode is Encode of packets, or EncodeBatch of body when packets is nil.
func (encoder *Encoder) encode(packets [][]byte, body []byte) error {
	buf := internal.BufferPool.Get().(*bytes.Buffer)
	var compressedBuf *bytes.Buffer
	defer func() {
		// Reset the buffer, so we can return it to the buffer pool safely. A buffer grown by
		// one huge batch (a join's registries are about 2 MB) is dropped instead: kept, every
		// join would leave one in the pool.
		if buf.Cap() <= maxPooledEncoderBufferCap {
			buf.Reset()
			internal.BufferPool.Put(buf)
		}
		if compressedBuf != nil && compressedBuf.Cap() <= maxPooledEncoderBufferCap {
			compressedBuf.Reset()
			internal.BufferPool.Put(compressedBuf)
		}
	}()

	compression := encoder.compression
	_, _ = buf.Write(encoder.header)
	if compression != nil && !encoder.legacyCompression {
		_ = buf.WriteByte(0)
	}
	batchStart := buf.Len()

	batch := body
	if packets != nil {
		// Room for the whole batch at once: a join's batch of registries is megabytes, and
		// growing to it step by step copies it several times.
		size := 0
		for _, packet := range packets {
			size += 5 + len(packet)
		}
		buf.Grow(size + 8)
		var l [5]byte
		for _, packet := range packets {
			// Each packet is prefixed with a varuint32 specifying the length of the packet.
			_, _ = buf.Write(l[:putVaruint32(&l, uint32(len(packet)))]) //nolint:gosec // packets are far below 4 GB
			_, _ = buf.Write(packet)
		}
		batch = buf.Bytes()[batchStart:]
	}
	// uncompressed is the batch sent as it is, after the header in buf.
	uncompressed := func() []byte {
		if packets == nil {
			buf.Grow(len(body) + 8)
			_, _ = buf.Write(body)
		}
		return buf.Bytes()
	}

	var data []byte
	switch {
	case compression == nil:
		data = uncompressed()
	case encoder.legacyCompression:
		compressedBuf = internal.BufferPool.Get().(*bytes.Buffer)
		_, _ = compressedBuf.Write(encoder.header)
		var err error
		if appender, ok := compression.(appendCompression); ok {
			if n := appender.MaxCompressedLen(len(batch)); n > 0 {
				compressedBuf.Grow(n)
			}
			data, err = appender.CompressAppend(compressedBuf.Bytes(), batch)
		} else {
			compressed, compressErr := compression.Compress(batch)
			err = compressErr
			data = append(compressedBuf.Bytes(), compressed...)
		}
		if err != nil {
			return fmt.Errorf("compress legacy batch: %w", err)
		}
	case len(batch) < encoder.compressionThreshold:
		data = uncompressed()
		data[len(encoder.header)] = byte(NopCompression.EncodeCompression())
	default:
		compressedBuf = internal.BufferPool.Get().(*bytes.Buffer)
		_, _ = compressedBuf.Write(encoder.header)
		_ = compressedBuf.WriteByte(byte(compression.EncodeCompression()))
		var err error
		if appender, ok := compression.(appendCompression); ok {
			if n := appender.MaxCompressedLen(len(batch)); n > 0 {
				compressedBuf.Grow(n)
			}
			dst := compressedBuf.Bytes()
			data, err = appender.CompressAppend(dst, batch)
		} else {
			dst := compressedBuf.Bytes()
			var compressed []byte
			compressed, err = compression.Compress(batch)
			data = append(dst, compressed...) //nolint:gocritic // dst is reused as data on purpose
		}
		if err != nil {
			return fmt.Errorf("compress batch: %w", err)
		}
	}

	if encoder.encrypt != nil {
		// If the encryption session is not nil, encryption is enabled, meaning we should encrypt the
		// compressed data of this packet.
		data = slices.Grow(data, 8)
		data = encoder.encrypt.Encrypt(data)
	}
	if _, err := encoder.w.Write(data); err != nil {
		return fmt.Errorf("write batch: %w", err)
	}
	return nil
}

// putVaruint32 writes x to b with a size of 1-5 bytes and returns the number of
// bytes written.
func putVaruint32(b *[5]byte, x uint32) int {
	i := 0
	for x >= 0x80 {
		b[i] = byte(x) | 0x80
		i++
		x >>= 7
	}
	b[i] = byte(x)
	return i + 1
}
