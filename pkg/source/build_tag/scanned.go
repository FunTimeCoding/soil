package build_tag

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"path/filepath"
	"strings"
)

func Scanned(
	directory string,
	path string,
) bool {
	if !strings.HasSuffix(path, soil.GoExtension) {
		return false
	}

	relative, e := filepath.Rel(directory, filepath.Dir(path))

	if e != nil || !filepath.IsLocal(relative) {
		return false
	}

	if relative == soil.CurrentDirectory {
		return true
	}

	for _, name := range strings.Split(relative, string(filepath.Separator)) {
		if source.IsExcludedDirectory(name) {
			return false
		}
	}

	return true
}
