package protodef

// Names of the fields that are not made from a Go name: those of the hand-written types and those
// the generator makes up.
const (
	// fieldEntries is an array that is not read into a slice of its own.
	fieldEntries = "entries"
	// fieldValue is a value without a name.
	fieldValue = "value"
	// fieldLength is a length whose own name an implementation could not use.
	fieldLength = "length"
	// fieldName is the name of the packet in typePacket.
	fieldName = "name"
	// fieldParams holds the packet's fields in typePacket.
	fieldParams = "params"
	// fieldEventType is the type of an event, read by the IO method of that name.
	fieldEventType = "event_type"
	// fieldEventOrdinal is the number of an event, read by the IO method of that name.
	fieldEventOrdinal = "event_ordinal"
	// fieldTransactionType is the type of an inventory transaction.
	fieldTransactionType = "transaction_type"
)

// Fields of the hand-written item types.
const (
	fieldNetworkID      = "network_id"
	fieldCount          = "count"
	fieldMetadata       = "metadata"
	fieldBlockRuntimeID = "block_runtime_id"
	fieldExtra          = "extra"
	fieldHasStackID     = "has_stack_id"
	fieldStackID        = "stack_id"
	fieldVariant        = "variant"
	fieldLegacyVariant  = "legacy_variant"
	fieldIdentifier     = "identifier"
	fieldAux            = "aux"
	fieldDescriptorType = "descriptor_type"
	fieldDescriptor     = "descriptor"
	fieldLegacyID       = "legacy_id"
	fieldAction         = "action"
	fieldNBTMarker      = "nbt_marker"
	fieldNBT            = "nbt"
	fieldVersion        = "version"
	fieldCanPlaceOn     = "can_place_on"
	fieldCanDestroy     = "can_destroy"
	fieldBlockingTick   = "blocking_tick"
)

// Fields of the vectors and colours.
const (
	fieldX     = "x"
	fieldY     = "y"
	fieldZ     = "z"
	fieldRed   = "r"
	fieldGreen = "g"
	fieldBlue  = "b"
)

// shieldItemIDPath is where bedrock-protocol keeps the shield's network ID, known only at runtime.
const shieldItemIDPath = "/ShieldItemID"
