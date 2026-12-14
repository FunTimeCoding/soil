package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/system/mock_process_client"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		t:         t,
		Directory: t.TempDir(),
		Temporary: t.TempDir(),
		Clock: clock_tester.NewAt(
			time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		),
		Processes: mock_process_client.New(),
	}
}
