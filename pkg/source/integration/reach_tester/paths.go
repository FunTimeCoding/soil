package reach_tester

import "github.com/funtimecoding/soil/pkg/source/module_graph"

func Paths(nodes []*module_graph.Node) []string {
	result := make([]string, 0, len(nodes))

	for _, n := range nodes {
		result = append(result, n.Path)
	}

	return result
}
