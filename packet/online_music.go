package packet

import "github.com/helix-bedrock/protocol"

// The music playback states are written as their lowercase names, as BDS writes enum names.
const (
	MusicPlaybackStateLocal    = "local"
	MusicPlaybackStateOnline   = "online"
	MusicPlaybackStateNotFound = "notfound"
	MusicPlaybackStatePending  = "pending"
)

// ServerboundRequestOnlineMusicPlayback is sent by the client to ask the server how to play the music of a
// sound event, such as a music disc.
type ServerboundRequestOnlineMusicPlayback struct {
	// RequestID identifies the request. The server answers with the same ID.
	RequestID uint32
	// SoundEventName is the name of the sound event to play.
	SoundEventName string
}

// ID returns the packet's ID.
func (*ServerboundRequestOnlineMusicPlayback) ID() uint32 {
	return IDServerboundRequestOnlineMusicPlayback
}

func (pk *ServerboundRequestOnlineMusicPlayback) Marshal(io protocol.IO) {
	io.Uint32(&pk.RequestID)
	io.String(&pk.SoundEventName)
}

// ClientboundOnlineMusicPlaybackResponse is sent by the server in answer to
// ServerboundRequestOnlineMusicPlayback.
type ClientboundOnlineMusicPlaybackResponse struct {
	// RequestID is the ID of the request answered.
	RequestID uint32
	// State is how the music is played. It is one of the MusicPlaybackState constants.
	State string
	// SharedMetadata is the signed shared metadata of the content, a compact JWT.
	SharedMetadata string
	// PlaybackContent is the signed content to play, a compact JWT.
	PlaybackContent string
}

// ID returns the packet's ID.
func (*ClientboundOnlineMusicPlaybackResponse) ID() uint32 {
	return IDClientboundOnlineMusicPlaybackResponse
}

func (pk *ClientboundOnlineMusicPlaybackResponse) Marshal(io protocol.IO) {
	io.Uint32(&pk.RequestID)
	io.String(&pk.State)
	io.String(&pk.SharedMetadata)
	io.String(&pk.PlaybackContent)
}

// MusicPlaybackFailure is one failure in a ClientboundMusicPlaybackFailure packet.
type MusicPlaybackFailure struct {
	// State is the playback state that failed. It is one of the MusicPlaybackState constants.
	State string
	// Description describes the failure.
	Description string
}

// Marshal encodes/decodes a MusicPlaybackFailure.
func (x *MusicPlaybackFailure) Marshal(io protocol.IO) {
	io.String(&x.State)
	io.String(&x.Description)
}

// ClientboundMusicPlaybackFailure is sent by the server to report that music could not be played.
type ClientboundMusicPlaybackFailure struct {
	// Failures lists the failures.
	Failures []MusicPlaybackFailure
}

// ID returns the packet's ID.
func (*ClientboundMusicPlaybackFailure) ID() uint32 {
	return IDClientboundMusicPlaybackFailure
}

func (pk *ClientboundMusicPlaybackFailure) Marshal(io protocol.IO) {
	protocol.Slice(io, &pk.Failures)
}
