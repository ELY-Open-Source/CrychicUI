package gallery

import (
	"cmp"
	"slices"
)

var entries []Entry

// register adds a demo file's entries, in ID order.
func register(es ...Entry) {
	entries = append(entries, es...)
	slices.SortFunc(entries, func(a, b Entry) int { return cmp.Compare(a.ID, b.ID) })
}
