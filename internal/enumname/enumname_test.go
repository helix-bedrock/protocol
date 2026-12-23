package enumname

import "testing"

func TestTable(t *testing.T) {
	words := Table{1: "one", 2: "two"}
	for x, want := range map[int]string{-1: Unknown, 0: Unknown, 1: "one", 2: "two", 3: Unknown} {
		if got := words.Name(x); got != want {
			t.Errorf("Name(%d) = %q, want %q", x, got, want)
		}
	}
	if x, ok := words.Value("two"); x != 2 || !ok {
		t.Errorf("Value(two) = %d, %v", x, ok)
	}
	for _, w := range []string{"", "three", Unknown} {
		if x, ok := words.Value(w); x != 0 || ok {
			t.Errorf("Value(%q) = %d, %v", w, x, ok)
		}
	}
}
