package alert_page

import (
	"fmt"
	"time"
)

func episodeLength(d time.Duration) string {
	d = d.Round(time.Minute)

	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}

	if d < 24*time.Hour {
		return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
	}

	return fmt.Sprintf("%dd%dh", int(d.Hours())/24, int(d.Hours())%24)
}
