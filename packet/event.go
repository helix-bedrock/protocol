package packet

import (
	"github.com/helix-bedrock/protocol"
)

// Event is sent by the server to send an event with additional data. It is typically sent to the client for
// telemetry reasons, much like the SimpleEvent packet.
type Event struct {
	// EntityRuntimeID is, despite its name, the unique ID of the player the event is about, or -1 for no
	// player. The client reads it only when UsePlayerID is true.
	EntityRuntimeID int64
	// UsePlayerID is if the event is about the player EntityRuntimeID names. When it is false, the client
	// takes the event as its own local player's.
	UsePlayerID bool
	// Event is the event that is transmitted.
	Event protocol.Event
}

// ID returns the packet's ID.
func (*Event) ID() uint32 {
	return IDEvent
}

func (pk *Event) Marshal(io protocol.IO) {
	io.ActorRuntimeIDVarint64(&pk.EntityRuntimeID)
	io.EventType(&pk.Event)
	if pk.Event == nil {
		// Unknown event type: the reader already holds the error.
		return
	}
	io.Bool(&pk.UsePlayerID)
	io.EventOrdinal(&pk.Event)
	pk.Event.Marshal(io)
}
