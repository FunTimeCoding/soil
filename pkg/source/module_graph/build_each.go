package module_graph

import "github.com/funtimecoding/soil/pkg/vfs/warm_forest"

func BuildEach(
	f *warm_forest.Forest,
	roots ...string,
) []*Graph {
	result := make([]*Graph, 0, len(roots))

	for _, root := range roots {
		result = append(result, Build(f, root))
	}

	return result
}
