package dashboard_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/status"
	"github.com/funtimecoding/soil/pkg/time"
	stdTime "time"
)

func Summary(
	s *status.Status,
	lastPoll stdTime.Time,
) []string {
	last := "never"

	if !lastPoll.IsZero() {
		last = time.FormatCompact(lastPoll)
	}

	return []string{
		fmt.Sprintf("%d records", s.Total),
		fmt.Sprintf("%d firing", s.Firing),
		fmt.Sprintf("polled %s", last),
	}
}
