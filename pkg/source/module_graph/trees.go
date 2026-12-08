package module_graph

import (
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"maps"
	"slices"
)

func Trees(
	f *warm_forest.Forest,
	root string,
) []string {
	_, _, replaced := readModule(f, root)

	return append([]string{root}, slices.Sorted(maps.Values(replaced))...)
}
