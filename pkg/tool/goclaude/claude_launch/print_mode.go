package claude_launch

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"slices"
)

func printMode(arguments []string) bool {
	return slices.Contains(arguments, constant.PrintShortFlag) ||
		slices.Contains(arguments, constant.PrintLongFlag)
}
