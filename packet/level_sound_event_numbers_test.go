package packet

import "testing"

func TestSoundEventNumbers(t *testing.T) {
	if n, ok := SoundEventNumber(SoundEventHit); !ok || n != 1 || SoundEventName(1) != SoundEventHit {
		t.Fatalf("hit: %d %v %q", n, ok, SoundEventName(1))
	}
	if _, ok := SoundEventNumber(""); ok {
		t.Fatal("empty name has a number")
	}
	if SoundEventName(-1) != "" || SoundEventName(SoundEventCount) != "" {
		t.Fatal("out of range has a name")
	}
}
