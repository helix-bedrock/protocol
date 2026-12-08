package packet

import "github.com/helix-bedrock/protocol"

// Chat carries a chat message signed by the chat service, with optional formatting. Unlike Text, the
// message cannot be changed by the server without breaking its signature.
type Chat struct {
	// SignedChat is the signed message.
	SignedChat protocol.SignedChat
	// RoomID optionally identifies the chat room the message belongs to.
	RoomID protocol.Optional[string]
	// Formatting optionally adds text around the author's name and the message.
	Formatting protocol.Optional[protocol.ChatFormatting]
}

// ID returns the packet's ID.
func (*Chat) ID() uint32 {
	return IDChat
}

func (pk *Chat) Marshal(io protocol.IO) {
	protocol.Single(io, &pk.SignedChat)
	protocol.OptionalFunc(io, &pk.RoomID, io.String)
	protocol.OptionalMarshaler(io, &pk.Formatting)
}
