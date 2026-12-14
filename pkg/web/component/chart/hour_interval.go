package chart

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func hourInterval(span time.Duration) time.Duration {
	for _, d := range constant.ChartHourIntervals {
		if int(span/d) <= constant.ChartTickMaximum {
			return d
		}
	}

	return constant.ChartHourIntervals[len(constant.ChartHourIntervals)-1]
}
