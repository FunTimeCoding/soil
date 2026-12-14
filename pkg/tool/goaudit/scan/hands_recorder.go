package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
)

func handsRecorder(
	files []*ast.File,
	surface string,
	names []string,
) bool {
	for _, f := range files {
		if passesName(f, surface, constant.NewFunction, names) {
			return true
		}
	}

	return false
}
