package log_check

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/console/status/option"
)

func formatContainer(
	name string,
	count int,
	f *option.Format,
) string {
	if f.UseColor && count > 0 {
		return consoleConstant.Green("%s", name)
	}

	return name
}
