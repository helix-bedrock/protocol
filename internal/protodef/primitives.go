package protodef

// ioPrimitive returns the ProtoDef type of an IO method with a fixed encoding. The types
// follow the reader: Varint32 is a zigzag varint, Varuint32 a plain one, and every
// fixed-width integer and float is little-endian except BEInt32.
func ioPrimitive(name string) (any, bool) {
	switch name {
	case ioUint8:
		return typeU8, true
	case ioInt8:
		return typeI8, true
	case ioBool:
		return typeBool, true
	case ioUint16:
		return typeLU16, true
	case ioInt16:
		return typeLI16, true
	case ioUint32, ioRGBA, ioARGB:
		return typeLU32, true
	case ioInt32:
		return typeLI32, true
	case ioBEInt32:
		return typeI32, true
	case ioUint64, ioActorUniqueIDUint64:
		return typeLU64, true
	case ioInt64, ioActorUniqueIDInt64:
		return typeLI64, true
	case ioFloat32:
		return typeLF32, true
	case ioFloat64:
		return typeLF64, true
	case ioVaruint32, ioActorRuntimeIDVaruint32:
		return typeVarint, true
	case ioVarint32:
		return typeZigzag32, true
	case ioVaruint64, ioActorRuntimeID, ioActorUniqueIDVaruint64:
		return typeVarint64, true
	case ioVarint64, ioActorRuntimeIDVarint64, ioActorUniqueID:
		return typeZigzag64, true
	case ioString:
		return typeString, true
	case ioStringUTF:
		return typeShortString, true
	case ioByteSlice:
		return typeByteArray, true
	case ioBytes:
		return typeRestBuffer, true
	case ioVec3:
		return typeVec3F, true
	case ioVec2:
		return typeVec2F, true
	case ioBlockPos:
		return typeBlockCoordinates, true
	// SoundPos is a BlockPos holding the position times 8.
	case ioSoundPos:
		return typeSoundPosition, true
	case ioChunkPos:
		return typeChunkCoordinates, true
	case ioSubChunkPos:
		return typeVec3LI, true
	// ByteFloat is an angle in 1/256ths of a turn.
	case ioByteFloat:
		return typeByteRot, true
	case ioRGB:
		return typeColourRGBf, true
	case ioUUID:
		return typeUUID, true
	// Bitset is an unsigned LEB128 integer of any width. Every Bitset in the protocol
	// is at most 131 bits wide, which varint128 reads as long as the top bits are unset.
	case ioBitset:
		return typeVarint128, true
	}
	return nil, false
}

// isIOIgnored reports whether an IO or Reader method checks or reports but reads nothing.
func isIOIgnored(name string) bool {
	switch name {
	case ioErr, ioShieldID, ioUnknownEnumOption, ioInvalidValue, ioSliceLength, ioCheckRemaining, ioFail, ioFailf:
		return true
	}
	return false
}

// isIOError reports whether an IO method marks a branch as only reached on invalid data.
func isIOError(name string) bool {
	switch name {
	case ioUnknownEnumOption, ioInvalidValue, ioFail, ioFailf:
		return true
	}
	return false
}

// ioInline reports whether a composite IO method reads only part of a value (the type of
// a polymorphic value, or a number derived from it), so its fields belong to the
// container of the caller instead of a type of their own. It returns the name of the
// field the method reads.
func ioInline(name string) (string, bool) {
	switch name {
	case ioEventType:
		return fieldEventType, true
	case ioEventOrdinal:
		return fieldEventOrdinal, true
	case ioTransactionDataType:
		return fieldTransactionType, true
	}
	return "", false
}

// declaredNatives are the custom types a ProtoDef implementation has to provide. They
// are declared "native" in the schema as minecraft-data does.
func declaredNatives() []string {
	return []string{typeVarint64, typeZigzag32, typeZigzag64, typeUUID, typeByteRot, typeRestBuffer, typeEncapsulated, typeNBT, typeLNBT}
}

// aliases are the named composite types the primitives above refer to.
func aliases() *Map {
	m := NewMap()
	m.Set(typeString, []any{formPString, map[string]any{optCountType: typeVarint}})
	m.Set(typeShortString, []any{formPString, map[string]any{optCountType: typeLI16}})
	m.Set(typeByteArray, []any{formBuffer, map[string]any{optCountType: typeVarint}})
	m.Set(typeVec3F, container([]*Field{{Name: fieldX, Type: typeLF32}, {Name: fieldY, Type: typeLF32}, {Name: fieldZ, Type: typeLF32}}))
	m.Set(typeVec2F, container([]*Field{{Name: fieldX, Type: typeLF32}, {Name: fieldY, Type: typeLF32}}))
	m.Set(typeBlockCoordinates, container([]*Field{{Name: fieldX, Type: typeZigzag32}, {Name: fieldY, Type: typeZigzag32}, {Name: fieldZ, Type: typeZigzag32}}))
	m.Set(typeSoundPosition, container([]*Field{{Name: fieldX, Type: typeZigzag32}, {Name: fieldY, Type: typeZigzag32}, {Name: fieldZ, Type: typeZigzag32}}))
	m.Set(typeChunkCoordinates, container([]*Field{{Name: fieldX, Type: typeZigzag32}, {Name: fieldZ, Type: typeZigzag32}}))
	m.Set(typeVec3LI, container([]*Field{{Name: fieldX, Type: typeLI32}, {Name: fieldY, Type: typeLI32}, {Name: fieldZ, Type: typeLI32}}))
	m.Set(typeColourRGBf, container([]*Field{{Name: fieldRed, Type: typeLF32}, {Name: fieldGreen, Type: typeLF32}, {Name: fieldBlue, Type: typeLF32}}))
	return m
}
