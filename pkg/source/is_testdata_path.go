package source

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
	"slices"
	"strings"
)

func IsTestdataPath(path string) bool {
	return slices.Contains(
		strings.Split(
			filepath.ToSlash(filepath.Dir(path)),
			stringsConstant.Slash,
		),
		systemConstant.TestdataPath,
	)
}
