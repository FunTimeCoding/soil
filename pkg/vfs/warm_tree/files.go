package warm_tree

import (
	"maps"
	"slices"
)

func (t *Tree) Files() []string {
	entries, _ := t.state()
	var result []string

	for _, p := range slices.Sorted(maps.Keys(entries)) {
		if !entries[p].Directory {
			result = append(result, p)
		}
	}

	return result
}
