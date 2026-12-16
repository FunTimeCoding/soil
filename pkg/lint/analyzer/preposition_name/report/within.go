package report

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func within(
	path string,
	paths []string,
) bool {
	if len(paths) == 0 {
		return true
	}

	for _, p := range paths {
		directory := join.Empty(strings.TrimSuffix(p, "/"), "/")

		if path == p || strings.HasPrefix(path, directory) {
			return true
		}
	}

	return false
}
