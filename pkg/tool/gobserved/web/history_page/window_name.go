package history_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"slices"
)

func WindowName(given string) string {
	if slices.Contains(constant.HistoryWindows, given) {
		return given
	}

	return constant.DayWindow
}
