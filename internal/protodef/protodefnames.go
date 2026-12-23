package protodef

// Types every ProtoDef implementation has.
const (
	// typeU8 is an unsigned byte.
	typeU8 = "u8"
	// typeI8 is a signed byte.
	typeI8 = "i8"
	// typeLU16 is a little-endian uint16.
	typeLU16 = "lu16"
	// typeLI16 is a little-endian int16.
	typeLI16 = "li16"
	// typeLU32 is a little-endian uint32.
	typeLU32 = "lu32"
	// typeLI32 is a little-endian int32.
	typeLI32 = "li32"
	// typeI32 is a big-endian int32.
	typeI32 = "i32"
	// typeLU64 is a little-endian uint64.
	typeLU64 = "lu64"
	// typeLI64 is a little-endian int64.
	typeLI64 = "li64"
	// typeLF32 is a little-endian float32.
	typeLF32 = "lf32"
	// typeLF64 is a little-endian float64.
	typeLF64 = "lf64"
	// typeVarint is an unsigned LEB128 integer of 32 bits.
	typeVarint = "varint"
	// typeVarint128 is an unsigned LEB128 integer of up to 128 bits.
	typeVarint128 = "varint128"
	// typeBool is one byte, 0 or 1.
	typeBool = "bool"
	// typeVoid is nothing: it reads no bytes.
	typeVoid = "void"
)

// Types an implementation has to provide itself (declaredNatives).
const (
	// typeVarint64 is an unsigned LEB128 integer of 64 bits.
	typeVarint64 = "varint64"
	// typeZigzag32 is a zigzag LEB128 integer of 32 bits.
	typeZigzag32 = "zigzag32"
	// typeZigzag64 is a zigzag LEB128 integer of 64 bits.
	typeZigzag64 = "zigzag64"
	// typeUUID is a UUID.
	typeUUID = "uuid"
	// typeByteRot is an angle in 1/256ths of a turn, one byte.
	typeByteRot = "byterot"
	// typeRestBuffer is every byte left.
	typeRestBuffer = "restBuffer"
	// typeEncapsulated is a value in a blob with its length in front.
	typeEncapsulated = "encapsulated"
	// typeNBT is NBT in network encoding.
	typeNBT = "nbt"
	// typeLNBT is NBT in little-endian encoding.
	typeLNBT = "lnbt"
)

// Types the schema declares from the ones above (aliases).
const (
	// typeString is a string with a varint length.
	typeString = "string"
	// typeShortString is a string with an int16 length.
	typeShortString = "ShortString"
	// typeByteArray is bytes with a varint length.
	typeByteArray = "ByteArray"
	// typeVec3F is three float32s.
	typeVec3F = "vec3f"
	// typeVec2F is two float32s.
	typeVec2F = "vec2f"
	// typeBlockCoordinates is a block position.
	typeBlockCoordinates = "BlockCoordinates"
	// typeSoundPosition is a block position holding a position times 8.
	typeSoundPosition = "SoundPosition"
	// typeChunkCoordinates is a chunk position.
	typeChunkCoordinates = "ChunkCoordinates"
	// typeVec3LI is three int32s.
	typeVec3LI = "vec3li"
	// typeColourRGBf is a colour as three float32s.
	typeColourRGBf = "ColourRGBf"
)

// Types the generator makes beside the one of each Go type.
const (
	// typePacket is any packet: its ID and its fields.
	typePacket = "mcpe_packet"
	// typeItemWithTick is the user data of a shield.
	typeItemWithTick = "ItemExtraDataWithBlockingTick"
	// typeItemWithoutTick is the user data of any other item.
	typeItemWithoutTick = "ItemExtraDataWithoutBlockingTick"
	// typePacketPrefix + a packet's name is the type of its fields.
	typePacketPrefix = "packet_"
)

// Forms of a type made from others, written as [form, options].
const (
	// formContainer is a list of fields read one after another.
	formContainer = "container"
	// formArray is a list of values of one type.
	formArray = "array"
	// formOption is a value that may be missing, after a bool that says so.
	formOption = "option"
	// formSwitch is a type chosen by the value of a field read before.
	formSwitch = "switch"
	// formMapper is an integer whose values have names.
	formMapper = "mapper"
	// formPString is a string with its length in front.
	formPString = "pstring"
	// formBuffer is bytes with their length in front.
	formBuffer = "buffer"
	// formNative is a type the ProtoDef implementation has to provide.
	formNative = "native"
)

// Options of the forms.
const (
	// optCountType is the type of the length in front of an array, string or buffer.
	optCountType = "countType"
	// optCount is the length of an array read before it: a field or a number.
	optCount = "count"
	// optType is the type of the elements or of the value inside.
	optType = "type"
	// optCompareTo is the field a switch looks at.
	optCompareTo = "compareTo"
	// optFields is the type for each value of the field, in a switch.
	optFields = "fields"
	// optDefault is the type for every other value, in a switch.
	optDefault = "default"
	// optLengthType is the type of the length in front of an encapsulated value.
	optLengthType = "lengthType"
	// optMappings is the names by value, in a mapper.
	optMappings = "mappings"
)
