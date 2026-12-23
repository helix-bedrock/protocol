package packet

import (
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/internal/enumname"
)

const (
	AnimateActionSwingArm = iota + 1
	_
	AnimateActionStopSleep
	AnimateActionCriticalHit
	AnimateActionMagicCriticalHit
)

const (
	AnimateSwingSourceNone = iota + 1
	AnimateSwingSourceBuild
	AnimateSwingSourceMine
	AnimateSwingSourceInteract
	AnimateSwingSourceAttack
	AnimateSwingSourceUseItem
	AnimateSwingSourceThrowItem
	AnimateSwingSourceDropItem
	AnimateSwingSourceEvent
)

// Animate is sent by the server to send a player animation from one player to all viewers of that player. It
// is used for a couple of actions, such as arm swimming and critical hits.
type Animate struct {
	// ActionType is the ID of the animation action to execute. It is one of the action type constants that
	// may be found above.
	ActionType uint8
	// EntityRuntimeID is the runtime ID of the player that the animation should be played upon. The runtime
	// ID is unique for each world session, and entities are generally identified in packets using this
	// runtime ID.
	EntityRuntimeID uint64
	Data            float32
	// SwingSource is the source for swing actions. It is one of the action type constants that
	// may be found above.
	SwingSource uint8
	// Hand is the hand the animation is played for. It is one of the protocol.HandSlot constants.
	Hand byte
}

// ID returns the packet's ID.
func (*Animate) ID() uint32 {
	return IDAnimate
}

func (pk *Animate) Marshal(io protocol.IO) {
	var swingSource protocol.Optional[string]
	if pk.SwingSource != 0 {
		swingSource = protocol.Option(swingSourceToString(pk.SwingSource))
	}
	io.Uint8(&pk.ActionType)
	io.ActorRuntimeID(&pk.EntityRuntimeID)
	io.Float32(&pk.Data)
	protocol.OptionalFunc(io, &swingSource, io.String)
	if val, ok := swingSource.Value(); ok {
		swingSourceFromString(io, &pk.SwingSource, val)
	}
	io.Uint8(&pk.Hand)
}

// swingSourceFromString reads the value of word s into x.
func swingSourceFromString(io protocol.IO, x *uint8, s string) {
	v, ok := swingSourceNames.Value(s)
	if !ok {
		io.InvalidValue(s, "swingSource", "unknown source")
		return
	}
	*x = uint8(v) //nolint:gosec // an index into a short table
}

// swingSourceNames are the words of the swing sources, by value.
var swingSourceNames = enumname.Table{
	AnimateSwingSourceNone:      "none",
	AnimateSwingSourceBuild:     "build",
	AnimateSwingSourceMine:      "mine",
	AnimateSwingSourceInteract:  "interact",
	AnimateSwingSourceAttack:    "attack",
	AnimateSwingSourceUseItem:   "useitem",
	AnimateSwingSourceThrowItem: "throwitem",
	AnimateSwingSourceDropItem:  "dropitem",
	AnimateSwingSourceEvent:     "event",
}

// swingSourceToString returns the word of value x.
func swingSourceToString(x uint8) string { return swingSourceNames.Name(int(x)) }
