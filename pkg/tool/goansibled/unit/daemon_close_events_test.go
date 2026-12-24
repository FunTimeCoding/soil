package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/base"
	"testing"
	"time"
)

func TestCloseKeepsEventLinesOfRunInFlight(t *testing.T) {
	s := base.New(t, base.WithEvents(constant.FixtureRunEvents))
	s.Hold()
	s.Start()
	s.AwaitRunning()
	closed := make(chan struct{})
	go func() {
		s.Daemon().Close()
		close(closed)
	}()
	s.Release()

	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("close did not return after the run finished")
	}

	runs := s.StoredRuns()
	assert.Count(t, 24, s.StoredLines(runs[0].Identifier))
	assert.String(t, "success", runs[0].Status)
}
