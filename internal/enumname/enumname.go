// Package enumname is for the enums the protocol writes as words: one table per enum gives both
// the word of a value and the value of a word.
package enumname

import "slices"

// Unknown is the word for a value that has none.
const Unknown = "unknown"

// Table holds an enum's words by value; an empty word is a value the enum does not have.
type Table []string

// Name returns the word of value x, or Unknown.
func (t Table) Name(x int) string {
	if x < 0 || x >= len(t) || t[x] == "" {
		return Unknown
	}
	return t[x]
}

// Value returns the value with a word; false when the enum does not have it.
func (t Table) Value(name string) (int, bool) {
	if name == "" {
		return 0, false
	}
	i := slices.Index(t, name)
	return max(i, 0), i >= 0
}
