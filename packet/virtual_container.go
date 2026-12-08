package packet

import "github.com/helix-bedrock/protocol"

const (
	VirtualContainerCloseKindRequest uint8 = iota
	VirtualContainerCloseKindClosed
	VirtualContainerCloseKindConfirmed
)

const (
	VirtualContainerCloseCauseUnknown uint8 = iota
	VirtualContainerCloseCauseUserClosed
	VirtualContainerCloseCauseServerRequested
	VirtualContainerCloseCauseUserBusy
	VirtualContainerCloseCauseClientNotReady
	VirtualContainerCloseCauseInvalidContents
	VirtualContainerCloseCauseUICreationFailed
	VirtualContainerCloseCauseUICancelled
)

// VirtualContainerOpen is sent by the server to open a container screen that has no block or entity behind
// it.
type VirtualContainerOpen struct {
	// ContainerID is the ID of the container. It is one of the protocol.Container constants.
	ContainerID uint8
	// SessionID identifies this open container until it is closed.
	SessionID uint64
	// Title is the title of the container screen.
	Title string
	// Slots holds the items in the container.
	Slots []protocol.ItemInstance
}

// ID returns the packet's ID.
func (*VirtualContainerOpen) ID() uint32 {
	return IDVirtualContainerOpen
}

func (pk *VirtualContainerOpen) Marshal(io protocol.IO) {
	io.Uint8(&pk.ContainerID)
	io.Varuint64(&pk.SessionID)
	io.String(&pk.Title)
	protocol.FuncSlice(io, &pk.Slots, io.ItemInstance)
}

// VirtualContainerClose is sent by the server or the client to close a container opened with
// VirtualContainerOpen, or to confirm that it closed.
type VirtualContainerClose struct {
	// SessionID is the session ID the container was opened with.
	SessionID uint64
	// Kind is one of the VirtualContainerCloseKind constants.
	Kind uint8
	// Cause is why the container closed. It is one of the VirtualContainerCloseCause constants.
	Cause uint8
}

// ID returns the packet's ID.
func (*VirtualContainerClose) ID() uint32 {
	return IDVirtualContainerClose
}

func (pk *VirtualContainerClose) Marshal(io protocol.IO) {
	io.Varuint64(&pk.SessionID)
	io.Uint8(&pk.Kind)
	io.Uint8(&pk.Cause)
}
