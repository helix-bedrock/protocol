package packet

import (
	"bytes"
	"testing"
)

// TestEncodeBatchSameBytes checks EncodeBatch of a built body writes the same batch as
// Encode of the packets, below and above the compression threshold and in the legacy
// format.
func TestEncodeBatchSameBytes(t *testing.T) {
	big := bytes.Repeat([]byte{IDLevelChunk, 1, 2, 3}, 300)
	for _, pks := range [][][]byte{{{IDText, 1}}, {{IDText, 1}, big, {IDText, 2}}} {
		var body []byte
		for _, pk := range pks {
			body = AppendBatchPacket(body, pk)
		}
		for _, setup := range []func(*Encoder){
			func(*Encoder) {},
			func(e *Encoder) { e.EnableCompression(FlateCompression, 256) },
			func(e *Encoder) { e.EnableLegacyCompression(FlateCompression) },
		} {
			var a, b bytes.Buffer
			ea, eb := NewEncoder(&a), NewEncoder(&b)
			setup(ea)
			setup(eb)
			if err := ea.Encode(pks); err != nil {
				t.Fatal(err)
			}
			if err := eb.EncodeBatch(body); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(a.Bytes(), b.Bytes()) {
				t.Fatalf("EncodeBatch wrote %x, Encode %x", b.Bytes(), a.Bytes())
			}
		}
	}
}
