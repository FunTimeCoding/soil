package concurrent_write

import (
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"slices"
)

func Guard(
	roots []string,
	graphs func() []*module_graph.Graph,
) layer.Guard {
	return func(
		touched []string,
		changed []string,
	) []string {
		var built []string

		for _, path := range changed {
			for _, root := range roots {
				if !system.InsideDirectory(root, path) ||
					!slices.ContainsFunc(
						touched,
						func(t string) bool {
							return system.InsideDirectory(root, t)
						},
					) {
					continue
				}

				if module_graph.Builds(root, path) {
					built = append(built, path)
				}

				break
			}
		}

		if len(built) == 0 || graphs == nil {
			return built
		}

		g := graphs()

		return Reached(g, packagePaths(g, touched), touched, built)
	}
}
