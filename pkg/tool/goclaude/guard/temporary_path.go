package guard

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"slices"
	"strings"
)

func temporaryPath(path string) bool {
	return slices.ContainsFunc(
		constant.TemporaryDirectories,
		func(d string) bool {
			return strings.HasPrefix(path, d) ||
				path == strings.TrimSuffix(d, "/")
		},
	)
}
