package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"time"
)

func chartStart(
	started *time.Time,
	now time.Time,
) time.Time {
	earliest := now.Add(-constant.ChartReach)

	if started == nil {
		return now.Add(-constant.ChartLead)
	}

	result := started.Add(-constant.ChartLead)

	if result.Before(earliest) {
		return earliest
	}

	return result
}
