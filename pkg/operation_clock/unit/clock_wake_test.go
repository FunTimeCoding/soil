package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"sync/atomic"
	"testing"
	"time"
)

func TestWakeRunsTickBeforeItsInterval(t *testing.T) {
	var ticks atomic.Int64
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error {
			ticks.Add(1)

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)
	w.Start(t.Context())
	defer w.Close()
	assert.Eventually(t, func() bool { return ticks.Load() == 1 })
	w.Wake()
	assert.Eventually(t, func() bool { return ticks.Load() == 2 })
}

func TestWakesDuringTickRunOneTickAfterIt(t *testing.T) {
	var ticks atomic.Int64
	release := make(chan struct{})
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error {
			if ticks.Add(1) == 1 {
				<-release
			}

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)
	w.Start(t.Context())
	defer w.Close()
	assert.Eventually(t, func() bool { return ticks.Load() == 1 })

	for range 5 {
		w.Wake()
	}

	close(release)
	assert.Eventually(t, func() bool { return ticks.Load() == 2 })
	time.Sleep(50 * time.Millisecond)
	assert.Integer(t, int64(2), ticks.Load())
}

func TestWakeBeforeStartAddsNoTick(t *testing.T) {
	var ticks atomic.Int64
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error {
			ticks.Add(1)

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)
	w.Wake()
	w.Start(t.Context())
	assert.Eventually(t, func() bool { return ticks.Load() == 1 })
	time.Sleep(50 * time.Millisecond)
	w.Close()
	assert.Integer(t, int64(1), ticks.Load())
}

func TestWakeAfterCloseReturns(t *testing.T) {
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error { return nil },
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)
	w.Start(t.Context())
	w.Close()
	w.Wake()
	w.Wake()
}

func TestWakeOnRunsTickWhenItsChannelSignals(t *testing.T) {
	var ticks atomic.Int64
	signal := make(chan struct{}, 1)
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error {
			ticks.Add(1)

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	).
		WakeSignal(signal)
	w.Start(t.Context())
	defer w.Close()
	assert.Eventually(t, func() bool { return ticks.Load() == 1 })
	signal <- struct{}{}
	assert.Eventually(t, func() bool { return ticks.Load() == 2 })
}
