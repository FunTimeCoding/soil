package string_constant

import (
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"path/filepath"
)

func collectConstants(
	s *load_source.Source,
	packageDirectory string,
) map[string][]KnownConstant {
	result := make(map[string][]KnownConstant)

	for _, path := range ConstantFiles(s, packageDirectory) {
		qualifier := "constant"

		if filepath.Dir(path) == packageDirectory {
			qualifier = ""
		}

		if file := s.Syntax(path); file != nil {
			parseConstants(result, file, qualifier)
		}
	}

	return result
}
