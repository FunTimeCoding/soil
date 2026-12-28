package view

import "github.com/funtimecoding/soil/pkg/source/index"

func dependentPaths(
	s *index.Snapshot,
	packagePaths []string,
) map[string]bool {
	result := map[string]bool{}

	for _, p := range packagePaths {
		for _, u := range s.Dependents(p) {
			result[u.Path] = true
		}
	}

	return result
}
