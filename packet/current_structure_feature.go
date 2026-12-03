package packet

import (
	"github.com/helix-bedrock/protocol"
)

// CurrentStructureFeature is sent by the server to let the client know the name of the structure feature
// that the player is currently occupying.
type CurrentStructureFeature struct {
	// CurrentFeature is the identifier of the structure feature that the player is currently occupying.
	// If the player is not occupying any structure feature, this field is empty.
	CurrentFeature string
}

// ID returns the packet's ID.
func (*CurrentStructureFeature) ID() uint32 {
	return IDCurrentStructureFeature
}

func (pk *CurrentStructureFeature) Marshal(io protocol.IO) {
	io.String(&pk.CurrentFeature)
}
