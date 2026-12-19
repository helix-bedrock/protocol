package nbt

import (
	"bytes"
	"strconv"
	"testing"
)

// reflectMap is a named map type: the map[string]any fast path does not take it, so it is
// encoded through reflection, as every map was before the fast path.
type reflectMap map[string]any

// toReflect turns m and every map[string]any nested in it into reflectMap, so all of it
// takes the reflection path.
func toReflect(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(reflectMap, len(x))
		for k, e := range x {
			out[k] = toReflect(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = toReflect(e)
		}
		return out
	}
	return v
}

// anyMapSample is a block entity shaped compound with every type the fast path writes,
// plus types it leaves to reflection (slices, arrays, named types, Raw).
func anyMapSample(keys int) map[string]any {
	m := map[string]any{
		"id": "Chest", "x": int32(-12), "y": int32(70), "z": int32(400),
		"isMovable": uint8(1), "Findable": false, "Lit": true,
		"short": int16(-3), "long": int64(1 << 40), "f": float32(0.5), "d": float64(-2.25),
		"Items": []any{
			map[string]any{"Name": "minecraft:stone", "Count": uint8(64), "Slot": uint8(0), "tag": map[string]any{"display": map[string]any{"Lore": []string{"a", "b"}}}},
			map[string]any{"Name": "minecraft:dirt", "Count": uint8(1), "Slot": uint8(3)},
		},
		"ints":  [3]int32{1, 2, 3},
		"bytes": [2]byte{4, 5},
		"named": reflectMap{"inner": int32(7)},
		"pos":   []int32{1, 2},
		"empty": map[string]any{},
	}
	for i := range keys {
		m["k"+strconv.Itoa(i)] = int32(i)
	}
	return m
}

// TestAnyMapSameBytes checks that the map[string]any fast path writes the same bytes as
// the reflection path, for every encoding and for maps bigger than the key buffer.
func TestAnyMapSameBytes(t *testing.T) {
	for _, enc := range []Encoding{NetworkLittleEndian, LittleEndian, BigEndian} {
		for _, keys := range []int{0, anyMapKeys + 5} {
			m := anyMapSample(keys)
			fast, err := MarshalEncoding(m, enc)
			if err != nil {
				t.Fatalf("fast: %v", err)
			}
			slow, err := MarshalEncoding(toReflect(m), enc)
			if err != nil {
				t.Fatalf("reflect: %v", err)
			}
			if !bytes.Equal(fast, slow) {
				t.Fatalf("%T keys %d: bytes differ\nfast %x\nslow %x", enc, keys, fast, slow)
			}
		}
	}
}

// BenchmarkMarshalAnyMap encodes a block entity shaped compound, as block entity sends
// and saves do.
func BenchmarkMarshalAnyMap(b *testing.B) {
	m := anyMapSample(0)
	var buf bytes.Buffer
	run := func(name string, v any) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				buf.Reset()
				if err := NewEncoderWithEncoding(&buf, NetworkLittleEndian).Encode(v); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	run("fast", m)
	run("reflect", toReflect(m))
}
