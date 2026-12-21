package nbt

import (
	"errors"
	"strings"
	"testing"
)

// Over the network a string may be longer than 16 bits of length can say.
func TestLongNetworkString(t *testing.T) {
	in := map[string]any{"s": strings.Repeat("a", 70000)}
	data, err := Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := Unmarshal(data, &out); err != nil || out["s"] != in["s"] {
		t.Errorf("read back wrong: %v", err)
	}
	if err := Unmarshal(data[:len(data)-2], &out); !errors.As(err, new(BufferOverrunError)) {
		t.Errorf("a cut off string gave %v", err)
	}
	if _, err := MarshalEncoding(in, LittleEndian); err == nil {
		t.Error("a string too long for a 16 bit length was written")
	}
}
