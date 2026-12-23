package protodef

// The generator recognises what it reads in the protocol package by the names of the Go
// identifiers there. They are all here; TestGoNamesExist checks that the package has the methods and
// helpers, and the generator reports any other that is missing.

// Methods of protocol.IO that are not followed into the Reader: what they read is said in
// ioPrimitive, ioInline and overrides, or they read nothing (isIOIgnored).
const (
	ioUint8                   = "Uint8"
	ioInt8                    = "Int8"
	ioBool                    = "Bool"
	ioUint16                  = "Uint16"
	ioInt16                   = "Int16"
	ioUint32                  = "Uint32"
	ioRGBA                    = "RGBA"
	ioARGB                    = "ARGB"
	ioInt32                   = "Int32"
	ioBEInt32                 = "BEInt32"
	ioUint64                  = "Uint64"
	ioActorUniqueIDUint64     = "ActorUniqueIDUint64"
	ioInt64                   = "Int64"
	ioActorUniqueIDInt64      = "ActorUniqueIDInt64"
	ioFloat32                 = "Float32"
	ioFloat64                 = "Float64"
	ioVaruint32               = "Varuint32"
	ioActorRuntimeIDVaruint32 = "ActorRuntimeIDVaruint32"
	ioVarint32                = "Varint32"
	ioVaruint64               = "Varuint64"
	ioActorRuntimeID          = "ActorRuntimeID"
	ioActorUniqueIDVaruint64  = "ActorUniqueIDVaruint64"
	ioVarint64                = "Varint64"
	ioActorRuntimeIDVarint64  = "ActorRuntimeIDVarint64"
	ioActorUniqueID           = "ActorUniqueID"
	ioString                  = "String"
	ioStringUTF               = "StringUTF"
	ioByteSlice               = "ByteSlice"
	ioBytes                   = "Bytes"
	ioVec3                    = "Vec3"
	ioVec2                    = "Vec2"
	ioBlockPos                = "BlockPos"
	ioSoundPos                = "SoundPos"
	ioChunkPos                = "ChunkPos"
	ioSubChunkPos             = "SubChunkPos"
	ioByteFloat               = "ByteFloat"
	ioRGB                     = "RGB"
	ioUUID                    = "UUID"
	ioBitset                  = "Bitset"
	ioErr                     = "Err"
	ioShieldID                = "ShieldID"
	ioUnknownEnumOption       = "UnknownEnumOption"
	ioInvalidValue            = "InvalidValue"
	ioSliceLength             = "SliceLength"
	ioEventType               = "EventType"
	ioEventOrdinal            = "EventOrdinal"
	ioTransactionDataType     = "TransactionDataType"
	ioItem                    = "Item"
	ioItemInstance            = "ItemInstance"
	ioStackRequestItem        = "StackRequestItem"
	ioItemDescriptorCount     = "ItemDescriptorCount"
	ioStackRequestAction      = "StackRequestAction"
	ioNBT                     = "NBT"
	ioNBTList                 = "NBTList"
)

// Methods of protocol.Reader outside protocol.IO that read nothing.
const (
	ioCheckRemaining = "checkRemaining"
	ioFail           = "fail"
	ioFailf          = "failf"
)

// Generic helpers of the protocol package that take what they read as an argument.
const (
	helperSlice                 = "Slice"
	helperSliceMax              = "SliceMax"
	helperSliceUint8Length      = "SliceUint8Length"
	helperSliceUint32Length     = "SliceUint32Length"
	helperSliceOfLen            = "SliceOfLen"
	helperSliceOfLenMax         = "sliceOfLenMax"
	helperFuncSlice             = "FuncSlice"
	helperFuncIOSlice           = "FuncIOSlice"
	helperFuncSliceUint32Length = "FuncSliceUint32Length"
	helperFuncSliceOfLen        = "FuncSliceOfLen"
	helperFuncIOSliceOfLen      = "FuncIOSliceOfLen"
	helperSingle                = "Single"
	helperOptionalFunc          = "OptionalFunc"
	helperOptionalMarshaler     = "OptionalMarshaler"
	helperIntegerFunc           = "IntegerFunc"
)

// Other identifiers of the protocol package.
const (
	// goIO is the interface packets are read and written through.
	goIO = "IO"
	// goReader is the IO that reads.
	goReader = "Reader"
	// goMarshal is the method that reads or writes a packet or a type.
	goMarshal = "Marshal"
	// goMarshalFuncPrefix starts the name of a function that reads the type named after it.
	goMarshalFuncPrefix = "marshal"
	// goOptional is the generic type of a value that may be missing.
	goOptional = "Optional"
	// goOptionalValue is the method of goOptional that returns the value and whether there is one.
	goOptionalValue = "Value"
	// goNetworkLittleEndian is the NBT encoding of the network.
	goNetworkLittleEndian = "NetworkLittleEndian"
	// goLittleEndian is the NBT encoding of files.
	goLittleEndian = "LittleEndian"
	// goErrVar is how every variable that holds an error is called.
	goErrVar = "err"
	// goInit is the function that fills the packet pool.
	goInit = "init"
	// packetFolder is the folder of the packet package in the module.
	packetFolder = "packet"
	// goLookupStackRequestAction is the function that makes the type of each stack request action.
	goLookupStackRequestAction = "lookupStackRequestAction"
	// goPlaceInContainer is the ID of the first of the two actions that are never sent.
	goPlaceInContainer = "StackRequestActionPlaceInContainer"
	// goShieldName is the constant with the identifier of the shield, the only item with a blocking
	// tick.
	goShieldName = "shieldName"
	// goWordDefault, goWordMoLang and goWordItemTag are the constants with the words sent for the
	// item descriptors goDescriptorDefault, goDescriptorMoLang and goDescriptorItemTag.
	goWordDefault = "descriptorWordDefault"
	goWordMoLang  = "descriptorWordMoLang"
	goWordItemTag = "descriptorWordItemTag"

	goDescriptorDefault = "DefaultItemDescriptor"
	goDescriptorMoLang  = "MoLangItemDescriptor"
	goDescriptorItemTag = "ItemTagItemDescriptor"
)

// The go command that gives the compiled packages, and the file with the module's path.
const (
	goCommand = "go"
	goList    = "list"
	goModFile = "go.mod"
)

// The two bools as they are written in Go and as keys of a switch.
const (
	keyTrue  = "true"
	keyFalse = "false"
)

// Parts of a place, the text that says where a value is read into.
const (
	// localPlace starts the place of a local variable.
	localPlace = "L:"
	// optionValueSuffix ends the place of the value inside an option.
	optionValueSuffix = ".val"
)

// overrideKey + an IO method's name is the key its hand-written type is registered with.
const overrideKey = "override:"
