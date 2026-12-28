package index

import (
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"slices"
	"strings"
)

func (s *Snapshot) Dependents(path string) []*module_graph.Node {
	if s.Covers(path) {
		return module_graph.Dependents(s.graph, path)
	}

	s.lock.Lock()
	defer s.lock.Unlock()
	known := map[string]bool{path: true}
	var result []*module_graph.Node

	for _, u := range s.graph.Units {
		if slices.ContainsFunc(
			u.Imports,
			func(i string) bool { return s.reaching(i, known) },
		) {
			result = append(result, u)
		}
	}

	slices.SortFunc(
		result,
		func(a, b *module_graph.Node) int {
			return strings.Compare(a.Path, b.Path)
		},
	)

	return result
}
