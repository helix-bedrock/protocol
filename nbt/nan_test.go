package nbt

import (
	"encoding/binary"
	"math"
	"testing"
)

// NaN is written as 0 and read as 0.
func TestNoNaN(t *testing.T) {
	nan := math.NaN()
	data, err := MarshalEncoding(map[string]any{"d": nan, "f": float32(nan), "l": []float32{float32(nan), 1.5}}, LittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := UnmarshalEncoding(data, &out, LittleEndian); err != nil {
		t.Fatal(err)
	}
	if l, _ := out["l"].([]any); out["d"] != 0.0 || out["f"] != float32(0) || len(l) != 2 || l[0] != float32(0) || l[1] != float32(1.5) {
		t.Errorf("got %v", out)
	}

	raw := binary.LittleEndian.AppendUint64([]byte{byte(tagFloat64), 0, 0}, math.Float64bits(nan))
	var d float64
	if err := UnmarshalEncoding(raw, &d, LittleEndian); err != nil || d != 0 {
		t.Errorf("read a NaN double as %v, %v", d, err)
	}
	raw = binary.LittleEndian.AppendUint32([]byte{byte(tagFloat32), 0, 0}, math.Float32bits(float32(nan)))
	var f float32
	if err := UnmarshalEncoding(raw, &f, LittleEndian); err != nil || f != 0 {
		t.Errorf("read a NaN float as %v, %v", f, err)
	}
}
