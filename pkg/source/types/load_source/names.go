package load_source

import (
	"os"
	"path/filepath"
	"slices"
)

func (s *Source) Names(directory string) []string {
	var result []string

	if entries, e := os.ReadDir(directory); e == nil {
		for _, n := range entries {
			if !n.IsDir() {
				result = append(result, n.Name())
			}
		}
	}

	for path := range s.overlay {
		if filepath.Dir(path) == directory {
			result = append(result, filepath.Base(path))
		}
	}

	slices.Sort(result)

	return slices.Compact(result)
}
