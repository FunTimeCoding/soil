package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"maps"
	"slices"
)

func (t *Tree) danglingFiles() []*dangling.Dangling {
	var result []*dangling.Dangling
	present := t.presentPaths()

	for _, owner := range slices.Sorted(maps.Keys(t.states)) {
		for _, path := range distinct(t.references[owner]) {
			if !present[path] {
				result = append(result, dangling.New(owner, path))
			}
		}
	}

	return result
}
