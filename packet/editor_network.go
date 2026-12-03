package packet

import (
	"github.com/helix-bedrock/protocol"
)

// EditorNetwork is a packet sent from the server to the client and vise-versa to communicate editor-mode related
// information. It carries one editor message: the name of its type and its data, both as strings, matching BDS.
type EditorNetwork struct {
	// RouteToManager specifies if the message is routed to the editor manager rather than to a single player.
	RouteToManager bool
	// RawVariantName is the name of the editor message type carried in RawVariantData.
	RawVariantName string
	// RawVariantData is the serialised editor message.
	RawVariantData string
}

// ID returns the packet's ID.
func (*EditorNetwork) ID() uint32 {
	return IDEditorNetwork
}

func (pk *EditorNetwork) Marshal(io protocol.IO) {
	io.Bool(&pk.RouteToManager)
	io.String(&pk.RawVariantName)
	io.String(&pk.RawVariantData)
}
