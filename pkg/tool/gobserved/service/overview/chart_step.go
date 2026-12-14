package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"time"
)

func chartStep(
	start time.Time,
	end time.Time,
) time.Duration {
	result := (end.Sub(start) / constant.ChartPoints).Truncate(time.Second)

	if result < constant.ChartStepMinimum {
		return constant.ChartStepMinimum
	}

	return result
}
