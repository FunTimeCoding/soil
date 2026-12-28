package unit

import (
	"context"
	"errors"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/time/daily_time"
	"sync/atomic"
	"testing"
	"time"
)

func TestOnceRunsTickOnce(t *testing.T) {
	var ticks atomic.Int64
	w := operation_clock.NewOnce(
		"alfa",
		func(context.Context) []error {
			ticks.Add(1)

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
	)
	w.Start(t.Context())
	w.Close()
	assert.Integer(t, int64(1), ticks.Load())
}

func TestCloseBeforeStartReturns(t *testing.T) {
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error { return nil },
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)
	closed := make(chan struct{})
	go func() {
		w.Close()
		w.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("close before start did not return")
	}
}

func TestCloseWaitsForRunningTick(t *testing.T) {
	entered := make(chan struct{})
	var finished atomic.Bool
	w := operation_clock.NewOnce(
		"alfa",
		func(x context.Context) []error {
			close(entered)
			<-x.Done()
			finished.Store(true)

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
	)
	w.Start(t.Context())
	<-entered
	w.Close()
	assert.True(t, finished.Load())
}

func TestTickCancelledByCloseReportsNothing(t *testing.T) {
	entered := make(chan struct{})
	r := memory.New()
	w := operation_clock.NewOnce(
		"alfa",
		func(x context.Context) []error {
			close(entered)
			<-x.Done()

			return []error{x.Err()}
		},
		logger.New(t.Context()),
		r,
	)
	w.Start(t.Context())
	<-entered
	w.Close()
	assert.Count(t, 0, r.Events())
}

func TestDailyWaitsForItsTimeInsteadOfTickingAtStart(t *testing.T) {
	var ticks atomic.Int64
	now := time.Now().UTC()
	w := operation_clock.NewDaily(
		"alfa",
		func(context.Context) []error {
			ticks.Add(1)

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		daily_time.New(now.Hour(), now.Minute(), time.UTC),
	)
	w.Start(t.Context())
	time.Sleep(50 * time.Millisecond)
	w.Close()
	assert.Integer(t, int64(0), ticks.Load())
}

func TestTickInFlightIsCancelledByClose(t *testing.T) {
	entered := make(chan struct{})
	seen := make(chan error, 1)
	w := operation_clock.New(
		"alfa",
		func(x context.Context) []error {
			close(entered)

			select {
			case <-x.Done():
				seen <- x.Err()
			case <-time.After(time.Second):
				seen <- nil
			}

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)
	w.Start(t.Context())
	<-entered
	w.Close()
	assert.True(t, errors.Is(<-seen, context.Canceled))
}

func TestTickContextEndsWithStartContext(t *testing.T) {
	received := make(chan context.Context, 1)
	w := operation_clock.New(
		"alfa",
		func(x context.Context) []error {
			received <- x

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)

	defer w.Close()
	x, cancel := context.WithCancel(t.Context())
	w.Start(x)
	y := <-received
	cancel()

	select {
	case <-y.Done():
	case <-time.After(time.Second):
		t.Fatal("the tick's context outlived the context Start received")
	}
}

func TestCancelledTickReportsNothing(t *testing.T) {
	entered := make(chan struct{})
	r := memory.New()
	w := operation_clock.New(
		"alfa",
		func(x context.Context) []error {
			close(entered)

			select {
			case <-x.Done():
			case <-time.After(time.Second):
			}

			return []error{fmt.Errorf("broken")}
		},
		logger.New(t.Context()),
		r,
		time.Hour,
	)

	defer w.Close()
	x, cancel := context.WithCancel(t.Context())
	polled := make(chan struct{})
	go func() {
		w.Poll(x)
		close(polled)
	}()
	<-entered
	cancel()
	<-polled
	assert.Count(t, 0, r.Events())
}

func TestDailyDelayReachesItsNextTime(t *testing.T) {
	w := operation_clock.NewDaily(
		"alfa",
		func(context.Context) []error { return nil },
		logger.New(t.Context()),
		memory.New(),
		daily_time.New(9, 0, time.UTC),
	)

	defer w.Close()
	assert.Any(
		t,
		90*time.Minute,
		w.Delay(time.Date(2026, time.May, 4, 7, 30, 0, 0, time.UTC)),
	)
}

func TestEveryDelayIsItsInterval(t *testing.T) {
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error { return nil },
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)

	defer w.Close()
	assert.Any(
		t,
		time.Hour,
		w.Delay(time.Date(2026, time.May, 4, 7, 30, 0, 0, time.UTC)),
	)
}

func TestReportableFailureIsCapturedAndQuietOneIsNot(t *testing.T) {
	r := memory.New()
	owned := operation_clock.New(
		"alfa",
		func(context.Context) []error {
			return []error{fmt.Errorf("broken"), validation.New("refused")}
		},
		logger.New(t.Context()),
		r,
		time.Hour,
	)

	defer owned.Close()
	owned.Poll(t.Context())
	assert.Count(t, 1, r.Events())
}

func TestEveryTicksAtStart(t *testing.T) {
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
	assert.Eventually(t, func() bool { return ticks.Load() == 1 })
	w.Close()
	assert.Integer(t, int64(1), ticks.Load())
}

func TestDelayedStartWaitsOneIntervalBeforeItsFirstTick(t *testing.T) {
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
	).
		WithDelayedStart()
	w.Start(t.Context())
	time.Sleep(50 * time.Millisecond)
	w.Close()
	assert.Integer(t, int64(0), ticks.Load())
}

func TestDelayedStartTicksAfterItsInterval(t *testing.T) {
	var ticks atomic.Int64
	w := operation_clock.New(
		"alfa",
		func(context.Context) []error {
			ticks.Add(1)

			return nil
		},
		logger.New(t.Context()),
		memory.New(),
		20*time.Millisecond,
	).
		WithDelayedStart()
	w.Start(t.Context())
	assert.Eventually(t, func() bool { return ticks.Load() >= 1 })
	w.Close()
}
