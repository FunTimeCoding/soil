package commit

import (
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"slices"
)

func reachDirectories(
	g *module_graph.Graph,
	root string,
	touched []string,
) []string {
	written := map[string]bool{}

	for _, path := range touched {
		if system.Encloses(root, path) {
			written[filepath.Dir(path)] = true
		}
	}

	if len(written) == 0 {
		return nil
	}

	var packagePaths []string
	known := map[string]bool{}

	for path, n := range g.Nodes {
		if written[n.Directory] {
			packagePaths = append(packagePaths, path)
			known[n.Directory] = true
		}
	}

	directories := map[string]bool{}

	for _, u := range module_graph.ReachUnits(g, packagePaths) {
		directories[u.Directory] = true
	}

	for d := range written {
		if !known[d] {
			directories[d] = true
		}
	}

	result := make([]string, 0, len(directories))

	for d := range directories {
		result = append(result, d)
	}

	slices.Sort(result)

	return result
}
