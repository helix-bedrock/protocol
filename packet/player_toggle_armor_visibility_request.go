package packet

import "github.com/helix-bedrock/protocol"

// PlayerToggleArmorVisibilityRequest is sent by the client to ask for its armour to be hidden or shown.
type PlayerToggleArmorVisibilityRequest struct {
	// HideArmor specifies if the armour should be hidden.
	HideArmor bool
}

// ID returns the packet's ID.
func (*PlayerToggleArmorVisibilityRequest) ID() uint32 {
	return IDPlayerToggleArmorVisibilityRequest
}

func (pk *PlayerToggleArmorVisibilityRequest) Marshal(io protocol.IO) {
	io.Bool(&pk.HideArmor)
}
