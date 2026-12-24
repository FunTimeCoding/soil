package report

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func selects(
	paths []string,
	path string,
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
