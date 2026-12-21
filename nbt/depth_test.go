package nbt

import (
	"strconv"
	"testing"
)

// Lists beside each other are not nested, whatever their elements are.
func TestManyListsInOneCompound(t *testing.T) {
	for _, list := range []any{[]byte{1}, []int32{1}, []int64{1}, []string{"a"}} {
		in := make(map[string]any, maximumNestingDepth+1)
		for i := range maximumNestingDepth + 1 {
			in[strconv.Itoa(i)] = list
		}
		data, err := MarshalEncoding(in, LittleEndian)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		if err := UnmarshalEncoding(data, &out, LittleEndian); err != nil || len(out) != len(in) {
			t.Errorf("%T: %d of %d lists, %v", list, len(out), len(in), err)
		}
	}
}
