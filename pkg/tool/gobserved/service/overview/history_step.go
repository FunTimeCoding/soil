package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"time"
)

func historyStep(
	start time.Time,
	end time.Time,
) time.Duration {
	result := end.Sub(start) / constant.HistoryPoints

	if rounded := result.Truncate(time.Minute); rounded < result {
		return rounded + time.Minute
	}

	return result
}
