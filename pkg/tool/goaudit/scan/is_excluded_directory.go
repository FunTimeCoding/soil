package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"strings"
)

func isExcludedDirectory(name string) bool {
	return name == constant.ToolDirectory || strings.HasPrefix(name, "mock_")
}
