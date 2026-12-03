package packet

import (
	"github.com/helix-bedrock/protocol"
)

// ServerBoundDataStore is sent by the client to update a data store property on the server.
type ServerBoundDataStore struct {
	// Update contains the data store update.
	Update protocol.DataStoreUpdate
}

// ID returns the packet's ID.
func (*ServerBoundDataStore) ID() uint32 {
	return IDServerBoundDataStore
}

func (pk *ServerBoundDataStore) Marshal(io protocol.IO) {
	protocol.Single(io, &pk.Update)
}
