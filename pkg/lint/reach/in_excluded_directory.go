package reach

import (
	"github.com/funtimecoding/soil/pkg/source"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"path/filepath"
	"strings"
)

func inExcludedDirectory(relative string) bool {
	for _, name := range strings.Split(
		filepath.ToSlash(relative),
		stringsConstant.Slash,
	) {
		if source.IsExcludedDirectory(name) {
			return true
		}
	}

	return false
}
