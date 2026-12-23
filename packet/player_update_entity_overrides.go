package packet

import (
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/internal/enumname"
)

const (
	PlayerUpdateEntityOverridesTypeClearAll = iota
	PlayerUpdateEntityOverridesTypeRemove
	PlayerUpdateEntityOverridesTypeInt
	PlayerUpdateEntityOverridesTypeFloat
)

// entityOverrideTypeNames are the words of the types above.
var entityOverrideTypeNames = enumname.Table{
	PlayerUpdateEntityOverridesTypeClearAll: "clearoverrides",
	PlayerUpdateEntityOverridesTypeRemove:   "removeoverride",
	PlayerUpdateEntityOverridesTypeInt:      "setintoverride",
	PlayerUpdateEntityOverridesTypeFloat:    "setfloatoverride",
}

// PlayerUpdateEntityOverrides is sent by the server to modify an entity's properties individually.
type PlayerUpdateEntityOverrides struct {
	// EntityUniqueID is the unique ID of the entity. The unique ID is a value that remains consistent across
	// different sessions of the same world, but most servers simply fill the runtime ID of the entity out for
	// this field.
	EntityUniqueID int64
	// PropertyIndex is the index of the property to modify. The index is unique for each property of an entity.
	PropertyIndex uint32
	// Type is the type of action to perform with the property. It is one of the constants above.
	Type uint32
	// IntValue is the new integer value of the property. It is only used when Type is set to
	// PlayerUpdateEntityOverridesTypeInt.
	IntValue int32
	// FloatValue is the new float value of the property. It is only used when Type is set to
	// PlayerUpdateEntityOverridesTypeFloat.
	FloatValue float32
}

// ID returns the packet's ID.
func (*PlayerUpdateEntityOverrides) ID() uint32 {
	return IDPlayerUpdateEntityOverrides
}

func (pk *PlayerUpdateEntityOverrides) Marshal(io protocol.IO) {
	io.ActorUniqueID(&pk.EntityUniqueID)
	io.Varuint32(&pk.PropertyIndex)
	io.Varuint32(&pk.Type)
	if pk.Type >= uint32(len(entityOverrideTypeNames)) {
		io.UnknownEnumOption(pk.Type, "entity override type")
		return
	}
	name := entityOverrideTypeNames.Name(int(pk.Type))
	io.String(&name)
	switch pk.Type {
	case PlayerUpdateEntityOverridesTypeClearAll, PlayerUpdateEntityOverridesTypeRemove:
	case PlayerUpdateEntityOverridesTypeInt:
		io.Int32(&pk.IntValue)
	case PlayerUpdateEntityOverridesTypeFloat:
		io.Float32(&pk.FloatValue)
	}
}
