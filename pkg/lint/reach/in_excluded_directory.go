package reach

import (
	"github.com/funtimecoding/soil/pkg/source"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"path/filepath"
	"slices"
	"strings"
)

func inExcludedDirectory(relative string) bool {
	return slices.ContainsFunc(
		strings.Split(filepath.ToSlash(relative), stringsConstant.Slash),
		source.IsExcludedDirectory,
	)
}
