package scan

import (
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"strings"
)

func isTestHomePath(path string) bool {
	if source.IsTestdataPath(path) {
		return true
	}

	segments := strings.Split(path, "/")
	limit := 3

	if len(segments) > 2 &&
		segments[0] == constant.PackageDirectory &&
		segments[1] == constant.ToolDirectory {
		limit = 4
	}

	for i, s := range segments {
		if source.IsTestHome(s) && i+1 <= limit {
			return true
		}
	}

	return false
}
