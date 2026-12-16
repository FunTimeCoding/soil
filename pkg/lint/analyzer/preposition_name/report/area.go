package report

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"strings"
)

func area(path string) string {
	parts := strings.Split(path, "/")
	depth := constant.AreaDepth

	if len(parts) > depth && parts[0] == constant.AreaPackage &&
		parts[1] == constant.AreaTool {
		depth++
	}

	if len(parts) <= depth {
		depth = len(parts) - 1
	}

	return strings.Join(parts[:depth], "/")
}
