package history_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"time"
)

func Span(window string) time.Duration {
	switch window {
	case constant.WeekWindow:
		return constant.HistoryWeekSpan
	case constant.MonthWindow:
		return constant.HistoryMonthSpan
	default:
		return constant.HistoryDaySpan
	}
}
