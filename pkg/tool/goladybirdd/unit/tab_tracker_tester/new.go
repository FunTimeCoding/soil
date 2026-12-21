package tab_tracker_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/tab_tracker"
	"testing"
	"time"
)

func New(
	t *testing.T,
	delay time.Duration,
) *Tester {
	t.Helper()
	result := &Tester{now: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), t: t}
	result.Map = tab_tracker.New(delay, func() time.Time { return result.now })

	return result
}
