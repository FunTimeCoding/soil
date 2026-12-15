package time

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func FormatSpan(d time.Duration) string {
	if d <= 0 {
		return constant.NoSpan
	}

	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}

	d = d.Round(time.Minute)

	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}

	if d < 24*time.Hour {
		return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
	}

	return fmt.Sprintf("%dd%dh", int(d.Hours())/24, int(d.Hours())%24)
}
