package message

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/console/status/option"
)

func formatLine(
	f *option.Format,
	result string,
) string {
	if result == "" {
		result = "(no text, attachment-only)"
	}

	if f.UseColor {
		result = consoleConstant.Cyan("%s", result)
	}

	return result
}
