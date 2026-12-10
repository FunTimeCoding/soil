package policy

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (w *Walk) encloses(path string) bool {
	for _, root := range w.roots {
		if strings.HasPrefix(path, join.Empty(root, "/")) {
			return true
		}
	}

	for _, prefix := range w.prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}
