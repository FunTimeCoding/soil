package integration

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/run"
	"testing"
	"time"
)

func TestRunOutlivingItsContextIsStopped(t *testing.T) {
	assert.WindowsSkip(t)
	x, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	began := time.Now()
	r := run.New().NoPanic()
	r.Start(x, "sleep", "5")
	assert.Error(t, r.Error)
	assert.True(t, time.Since(began) < 4*time.Second)
}

func TestRunWithinItsContextFinishes(t *testing.T) {
	assert.WindowsSkip(t)
	x, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := run.New().NoPanic()
	assert.String(t, "ready", r.Start(x, "echo", "ready"))
	assert.FatalOnError(t, r.Error)
}

func TestRunUnderWithoutCancelOutlivesItsCaller(t *testing.T) {
	assert.WindowsSkip(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	r := run.New().NoPanic()
	assert.String(
		t,
		"ready",
		r.Start(context.WithoutCancel(x), "echo", "ready"),
	)
	assert.FatalOnError(t, r.Error)
}

func TestCancelledRunErrorStopsItsChild(t *testing.T) {
	assert.WindowsSkip(t)
	x, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	began := time.Now()
	_, e := system.RunError(x, "sleep", "5")
	assert.Error(t, e)
	assert.True(t, time.Since(began) < 4*time.Second)
}
