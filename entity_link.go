package protocol

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/google/uuid"
)

const (
	// EntityLinkRemove is set to remove the link between two entities.
	EntityLinkRemove = iota
	// EntityLinkRider is set for entities that have control over the entity they're riding, such as in a
	// minecart.
	EntityLinkRider
	// EntityLinkPassenger is set for entities being a passenger of a vehicle they enter, such as the back
	// sit of a boat.
	EntityLinkPassenger
)

// EntityLink is a link between two entities, typically being one entity riding another.
type EntityLink struct {
	// RiddenEntityUniqueID is the entity unique ID of the entity that is being ridden. For a player sitting
	// in a boat, this is the unique ID of the boat.
	RiddenEntityUniqueID int64
	// RiderEntityUniqueID is the entity unique ID of the entity that is riding. For a player sitting in a
	// boat, this is the unique ID of the player.
	RiderEntityUniqueID int64
	// Type is one of the types above. It specifies the way the entity is linked to another entity.
	Type byte
	// Immediate is set to immediately dismount an entity from another. This should be set when the mount of
	// an entity is killed.
	Immediate bool
	// RiderInitiated specifies if the link was created by the rider, for example the player starting to ride
	// a horse by itself. This is generally true in vanilla environment for players.
	RiderInitiated bool
	// VehicleAngularVelocity is the angular velocity of the vehicle that the rider is riding.
	VehicleAngularVelocity float32
}

// Marshal encodes/decodes a single entity link.
func (x *EntityLink) Marshal(r IO) {
	r.ActorUniqueID(&x.RiddenEntityUniqueID)
	r.ActorUniqueID(&x.RiderEntityUniqueID)
	r.Uint8(&x.Type)
	r.Bool(&x.Immediate)
	r.Bool(&x.RiderInitiated)
	r.Float32(&x.VehicleAngularVelocity)
}

const (
	PassengerOfBlockEmoteStanding = iota
	PassengerOfBlockEmoteRiding
	PassengerOfBlockEmoteLaying
)

// PassengerOfBlockData places an entity on a block as its passenger, for example a player sitting on a
// block.
type PassengerOfBlockData struct {
	// BlockPosition is the position of the block the entity is a passenger of.
	BlockPosition BlockPos
	// Offset is the offset of the entity from the block.
	Offset mgl32.Vec3
	// Rotation is the rotation of the entity on the block.
	Rotation float32
	// RotationLimit limits how far the entity may rotate from Rotation.
	RotationLimit float32
	// EmoteType is the pose of the entity. It is one of the PassengerOfBlockEmote constants above.
	EmoteType uint8
	// BlockType is the hash of the block the entity sits on.
	BlockType uint64
	// PackUUID is the UUID of the pack that defines the block, or a zero UUID for a vanilla block.
	PackUUID uuid.UUID
}

// Marshal encodes/decodes a PassengerOfBlockData.
func (x *PassengerOfBlockData) Marshal(r IO) {
	r.BlockPos(&x.BlockPosition)
	r.Vec3(&x.Offset)
	r.Float32(&x.Rotation)
	r.Float32(&x.RotationLimit)
	r.Uint8(&x.EmoteType)
	r.Uint64(&x.BlockType)
	r.UUID(&x.PackUUID)
}
