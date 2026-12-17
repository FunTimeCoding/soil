package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestFirstSignalCancelsContextWithoutExiting(t *testing.T) {
	signals := make(chan os.Signal, 2)
	var exited atomic.Int64
	x, stop := interrupt.Watch(
		t.Context(),
		signals,
		time.Hour,
		func(code int) { exited.Store(int64(code)) },
	)
	defer stop()
	signals <- syscall.SIGINT
	assert.Eventually(t, func() bool { return x.Err() != nil })
	assert.Integer(t, int64(0), exited.Load())
}

func TestGraceWindowEndsProcessIgnoringContext(t *testing.T) {
	signals := make(chan os.Signal, 2)
	var exited atomic.Int64
	_, stop := interrupt.Watch(
		t.Context(),
		signals,
		20*time.Millisecond,
		func(code int) { exited.Store(int64(code)) },
	)
	defer stop()
	signals <- syscall.SIGINT
	assert.Eventually(t, func() bool { return exited.Load() == 130 })
}

func TestSecondSignalExitsAtOnce(t *testing.T) {
	signals := make(chan os.Signal, 2)
	var exited atomic.Int64
	_, stop := interrupt.Watch(
		t.Context(),
		signals,
		time.Hour,
		func(code int) { exited.Store(int64(code)) },
	)
	defer stop()
	signals <- syscall.SIGINT
	signals <- syscall.SIGTERM
	assert.Eventually(t, func() bool { return exited.Load() == 130 })
}

func TestStoppedBeforeGraceEndsNeverExits(t *testing.T) {
	signals := make(chan os.Signal, 2)
	var exited atomic.Int64
	x, stop := interrupt.Watch(
		t.Context(),
		signals,
		30*time.Millisecond,
		func(code int) { exited.Store(int64(code)) },
	)
	signals <- syscall.SIGINT
	assert.Eventually(t, func() bool { return x.Err() != nil })
	stop()
	time.Sleep(60 * time.Millisecond)
	assert.Integer(t, int64(0), exited.Load())
}

func TestUnsignalledContextStaysLiveUntilStopped(t *testing.T) {
	x, stop := interrupt.Watch(
		context.Background(),
		make(chan os.Signal),
		time.Hour,
		func(int) { t.Fatal("exited without a signal") },
	)
	assert.FatalOnError(t, x.Err())
	stop()
	assert.Error(t, x.Err())
}

func TestWithoutGraceFirstSignalNeverExits(t *testing.T) {
	signals := make(chan os.Signal, 2)
	var exited atomic.Int64
	x, stop := interrupt.Watch(
		t.Context(),
		signals,
		0,
		func(code int) { exited.Store(int64(code)) },
	)
	defer stop()
	signals <- syscall.SIGHUP
	assert.Eventually(t, func() bool { return x.Err() != nil })
	time.Sleep(60 * time.Millisecond)
	assert.Integer(t, int64(0), exited.Load())
}

func TestWithoutGraceSecondSignalExitsAtOnce(t *testing.T) {
	signals := make(chan os.Signal, 2)
	var exited atomic.Int64
	_, stop := interrupt.Watch(
		t.Context(),
		signals,
		0,
		func(code int) { exited.Store(int64(code)) },
	)
	defer stop()
	signals <- syscall.SIGTERM
	signals <- syscall.SIGTERM
	assert.Eventually(t, func() bool { return exited.Load() == 130 })
}
