package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"maps"
	"slices"
)

func (t *Tree) danglingStates() []*dangling.Dangling {
	var result []*dangling.Dangling

	for _, owner := range slices.Sorted(maps.Keys(t.states)) {
		for _, target := range distinct(t.includes[owner]) {
			if _, exists := t.states[target]; !exists {
				result = append(result, dangling.New(owner, target))
			}
		}
	}

	return result
}
