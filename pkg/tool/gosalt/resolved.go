package gosalt

import "github.com/funtimecoding/soil/pkg/system"

func resolved(
	work string,
	paths []string,
) []string {
	var result []string

	for _, p := range paths {
		result = append(result, system.ResolvePath(work, p))
	}

	return result
}
