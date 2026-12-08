package layer

import (
	"path/filepath"
	"slices"
)

func (l *Layer) changed(touched []string) []string {
	if !slices.ContainsFunc(
		touched,
		func(path string) bool {
			_, _, found := l.trees.FindTree(path)

			return found
		},
	) {
		return nil
	}
	l.trees.Refresh()
	changes, _ := l.trees.Changed(l.generation)
	var result []string

	for root, paths := range changes {
		for _, relative := range paths {
			result = append(
				result,
				filepath.Join(root, filepath.FromSlash(relative)),
			)
		}
	}

	return slices.Sorted(slices.Values(result))
}
