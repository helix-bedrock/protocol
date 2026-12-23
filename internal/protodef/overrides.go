package protodef

import (
	"go/constant"
	"go/types"
	"strconv"
)

// overrides are the IO methods whose Reader code cannot be followed statically, written
// by hand from reader.go. The test in this package decodes what the Writer writes with
// them, so they are checked like the generated types.
func overrides() map[string]func(g *gen) any {
	return map[string]func(g *gen) any{
		// The item encodings end in a length-prefixed user-data blob, which the Reader reads
		// with a second Reader over the blob, and whose last field is only there for the
		// shield item (a network ID only known at runtime, /ShieldItemID in bedrock-protocol).
		ioItem: func(g *gen) any {
			return container([]*Field{
				{Name: fieldNetworkID, Type: typeZigzag32},
				{Name: fieldCount, Type: typeLU16},
				{Name: fieldMetadata, Type: typeVarint},
				{Name: fieldBlockRuntimeID, Type: typeZigzag32},
				{Name: fieldExtra, Type: g.itemExtra(fieldNetworkID, shieldItemIDPath)},
			})
		},
		ioItemInstance: func(g *gen) any {
			return container([]*Field{
				{Name: fieldNetworkID, Type: typeLI16},
				{Name: fieldCount, Type: typeLU16},
				{Name: fieldMetadata, Type: typeVarint},
				{Name: fieldHasStackID, Type: typeBool},
				{Name: fieldStackID, Type: switchOf(fieldHasStackID, mapOf(keyTrue, typeZigzag32), typeVoid)},
				{Name: fieldBlockRuntimeID, Type: typeVarint},
				{Name: fieldExtra, Type: g.itemExtra(fieldNetworkID, shieldItemIDPath)},
			})
		},
		// StackRequestItem names its item, so the shield is found by its identifier.
		// Variant 0 is no item: it has no identifier, and its user data is empty. The rest of
		// the item is in each case, so that the shield switch only names a field of its own
		// container.
		ioStackRequestItem: func(g *gen) any {
			return container([]*Field{
				{Name: fieldVariant, Type: typeVarint},
				{Name: fieldLegacyVariant, Type: typeU8},
				{Anon: true, Type: switchOf(fieldVariant, mapOf(
					"0", container([]*Field{
						{Name: fieldCount, Type: typeLI16},
						{Name: fieldBlockRuntimeID, Type: typeVarint},
						{Name: fieldExtra, Type: encapsulated(typeVarint, g.itemUserData(typeItemWithoutTick, false))},
					}),
					"1", container([]*Field{
						{Name: fieldIdentifier, Type: typeString},
						{Name: fieldMetadata, Type: typeZigzag32},
						{Name: fieldCount, Type: typeLI16},
						{Name: fieldBlockRuntimeID, Type: typeVarint},
						{Name: fieldExtra, Type: g.itemExtra(fieldIdentifier, g.rootWord(goShieldName))},
					}),
				), nil)},
			})
		},
		// The descriptor type is sent as a string, then turned into an ID that picks the type.
		ioItemDescriptorCount: func(g *gen) any {
			return container([]*Field{
				{Name: fieldVariant, Type: typeVarint},
				{Anon: true, Type: switchOf(fieldVariant, mapOf(
					"0", container([]*Field{{Name: fieldAux, Type: typeZigzag32}}),
					"1", container([]*Field{
						{Name: fieldDescriptorType, Type: typeString},
						{Name: fieldDescriptor, Type: switchOf(fieldDescriptorType, mapOf(
							g.rootWord(goWordDefault), g.rootMarshaler(goDescriptorDefault),
							g.rootWord(goWordMoLang), g.rootMarshaler(goDescriptorMoLang),
							g.rootWord(goWordItemTag), g.rootMarshaler(goDescriptorItemTag),
						), nil)},
						{Name: fieldAux, Type: switchOf(fieldDescriptorType, mapOf(g.rootWord(goWordItemTag), typeZigzag32), typeVoid)},
					}),
				), nil)},
				{Name: fieldCount, Type: typeZigzag32},
			})
		},
		// The variant skips the IDs of the PlaceInContainer and TakeOutContainer actions, which
		// are never sent: variant 7 and up is action ID variant+2.
		ioStackRequestAction: func(g *gen) any {
			fields := NewMap()
			fn, _ := g.p.root.Scope().Lookup(goLookupStackRequestAction).(*types.Func)
			placeIn := g.rootConst(goPlaceInContainer)
			if t := g.lookupTable(fn); t != nil && placeIn >= 0 {
				for _, k := range t.keys {
					id, err := strconv.Atoi(k)
					if err != nil {
						continue
					}
					variant := id
					if id >= placeIn+2 {
						variant = id - 2
					} else if id >= placeIn {
						continue
					}
					fields.Set(strconv.Itoa(variant), g.topMarshalerType(t.types[k]))
				}
			} else {
				g.diags = append(g.diags, "protodef: lookupStackRequestAction or StackRequestActionPlaceInContainer not found")
			}
			return container([]*Field{
				{Name: fieldVariant, Type: typeVarint},
				{Name: fieldLegacyID, Type: typeU8},
				{Name: fieldAction, Type: switchOf(fieldVariant, fields, nil)},
			})
		},
	}
}

// itemExtra is the user-data blob of an item, with the blocking tick when the field at
// ref is the shield.
func (g *gen) itemExtra(ref, shield string) any {
	g.itemUserData(typeItemWithTick, true)
	g.itemUserData(typeItemWithoutTick, false)
	return switchOf(ref,
		mapOf(shield, encapsulated(typeVarint, typeItemWithTick)),
		encapsulated(typeVarint, typeItemWithoutTick))
}

func (g *gen) itemUserData(name string, shield bool) string {
	return g.fixedType(overrideKey+name, name, func() any {
		fields := []*Field{
			{Name: fieldNBTMarker, Type: typeLI16},
			{Name: fieldNBT, Type: switchOf(fieldNBTMarker, mapOf(
				"0", typeVoid,
				"-1", container([]*Field{{Name: fieldVersion, Type: typeU8}, {Name: fieldNBT, Type: typeLNBT}}),
			), typeLNBT)},
			{Name: fieldCanPlaceOn, Type: arrayOf(typeLU32, typeShortString)},
			{Name: fieldCanDestroy, Type: arrayOf(typeLU32, typeShortString)},
		}
		if shield {
			fields = append(fields, &Field{Name: fieldBlockingTick, Type: typeLI64})
		}
		return container(fields)
	})
}

func (g *gen) rootMarshaler(name string) any {
	o := g.p.root.Scope().Lookup(name)
	if o == nil {
		g.diags = append(g.diags, "protodef: no type "+name)
		return typeVoid
	}
	return g.topMarshalerType(o.Type())
}

// rootWord returns the value of a string constant of the root package.
func (g *gen) rootWord(name string) string {
	c, ok := g.p.root.Scope().Lookup(name).(*types.Const)
	if !ok || c.Val().Kind() != constant.String {
		g.diags = append(g.diags, "protodef: no string constant "+name)
		return ""
	}
	return constant.StringVal(c.Val())
}

// rootConst returns the value of an integer constant of the root package, or -1.
func (g *gen) rootConst(name string) int {
	c, ok := g.p.root.Scope().Lookup(name).(*types.Const)
	if !ok {
		return -1
	}
	n, err := strconv.Atoi(c.Val().ExactString())
	if err != nil {
		return -1
	}
	return n
}

// mapOf makes a Map from keys and values in turn: mapOf("a", 1, "b", 2).
func mapOf(kv ...any) *Map {
	m := NewMap()
	for i := 0; i+1 < len(kv); i += 2 {
		if k, ok := kv[i].(string); ok {
			m.Set(k, kv[i+1])
		}
	}
	return m
}
