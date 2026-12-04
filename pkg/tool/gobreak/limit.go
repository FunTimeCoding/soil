package gobreak

import (
	"github.com/funtimecoding/soil/pkg/test_event/test_run"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/constant"
	"time"
)

func Limit(baseline *test_run.Run) time.Duration {
	return max(
		baseline.LongestPackage()*constant.TimeoutFactor,
		constant.TimeoutFloor,
	)
}
