package string_constant

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"path/filepath"
	"strings"
)

func DirectorySources(
	s *load_source.Source,
	directory string,
) []string {
	var result []string

	for _, name := range s.Names(directory) {
		if !strings.HasSuffix(name, soil.GoExtension) ||
			strings.HasSuffix(name, soil.TestSuffix) {
			continue
		}

		result = append(result, filepath.Join(directory, name))
	}

	return result
}
