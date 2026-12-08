package warm_tree

import (
	"maps"
	"slices"
)

func (t *Tree) Paths() []string {
	entries, _ := t.state()

	return slices.Sorted(maps.Keys(entries))
}
