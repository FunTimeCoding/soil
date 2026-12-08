package module_graph

import (
	"path/filepath"
	"slices"
)

func Built(
	changes map[string][]string,
	roots ...string,
) []string {
	var result []string

	for _, root := range roots {
		clean := filepath.Clean(root)

		for _, relative := range changes[clean] {
			path := filepath.Join(clean, filepath.FromSlash(relative))

			if Builds(clean, path) {
				result = append(result, path)
			}
		}
	}

	return slices.Sorted(slices.Values(result))
}
