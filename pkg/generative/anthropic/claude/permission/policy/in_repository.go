package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (w *Walk) inRepository(directory string) bool {
	if slices.Contains(w.repositories, directory) {
		return true
	}

	for _, r := range w.roots {
		if directory == r ||
			strings.HasPrefix(directory, join.Empty(r, string(os.PathSeparator))) {
			return false
		}
	}

	for _, r := range w.repositories {
		if !strings.HasPrefix(directory, join.Empty(r, string(os.PathSeparator))) {
			continue
		}

		for d := directory; d != r; d = filepath.Dir(d) {
			if _, e := os.Lstat(filepath.Join(d, constant.GitMetadata)); e == nil {
				return false
			}
		}

		return true
	}

	return false
}
