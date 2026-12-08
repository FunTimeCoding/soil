package string_constant

import "github.com/funtimecoding/soil/pkg/source/types/load_source"

func ConstantFiles(
	s *load_source.Source,
	directory string,
) []string {
	return ListedConstantFiles(
		directory,
		func(listed string) []string {
			return DirectorySources(s, listed)
		},
	)
}
