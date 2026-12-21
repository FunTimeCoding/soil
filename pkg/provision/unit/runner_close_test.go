package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	"github.com/funtimecoding/soil/pkg/provision/types/runner_option"
	"github.com/funtimecoding/soil/pkg/provision/types/trigger"
	"github.com/funtimecoding/soil/pkg/provision/unit/runner_tester"
	"sync/atomic"
	"testing"
	"time"
)

func TestLifecycleClosesNeverStartedRunner(t *testing.T) {
	var setup atomic.Bool
	l := lifecycle.New(
		logger.New(context.Background()),
	).WithWorker(runner_tester.SetupProbe(t.Context(), &setup))
	start := time.Now()
	l.Close()
	assert.Less(t, time.Second, time.Since(start))
	assert.False(t, setup.Load())
}

func TestClosingRunnerEndsItsSetup(t *testing.T) {
	r := runner.New(
		runner_option.Option{
			SetupFunction: func(x context.Context) bool {
				<-x.Done()

				return false
			},
		},
		logger.New(context.Background()),
		memory.New(),
	)
	r.Start(t.Context())
	r.Close()

	select {
	case <-r.Finished():
	case <-time.After(time.Second):
		t.Fatal("setup kept running after close")
	}
}

func TestCancelledStartEndsRunnerSetup(t *testing.T) {
	r := runner.New(
		runner_option.Option{
			SetupFunction: func(x context.Context) bool {
				<-x.Done()

				return false
			},
		},
		logger.New(t.Context()),
		memory.New(),
	)
	defer r.Close()
	x, cancel := context.WithCancel(t.Context())
	r.Start(x)
	cancel()

	select {
	case <-r.Finished():
	case <-time.After(time.Second):
		t.Fatal("setup kept running after its start context ended")
	}
}

func TestCancelledStartEndsRunnerLoop(t *testing.T) {
	r := runner.New(
		runner_option.Option{
			CloneDirectory: t.TempDir(),
			SetupFunction:  func(context.Context) bool { return true },
		},
		logger.New(t.Context()),
		memory.New(),
	)
	defer r.Close()
	x, cancel := context.WithCancel(t.Context())
	r.Start(x)
	cancel()

	select {
	case <-r.Finished():
	case <-time.After(5 * time.Second):
		t.Fatal("the runner's loop kept running after its start context ended")
	}
}

func TestTriggerAfterCloseIsRefused(t *testing.T) {
	var setup atomic.Bool
	r := runner_tester.SetupProbe(t.Context(), &setup)
	r.Start(t.Context())
	r.Close()
	assert.Signalled(t, r.Finished())
	assert.True(t, unavailable.Is(r.Trigger(trigger.Request{})))
}

func TestSyncAfterCloseIsRefused(t *testing.T) {
	var setup atomic.Bool
	r := runner_tester.SetupProbe(t.Context(), &setup)
	r.Start(t.Context())
	r.Close()
	assert.Signalled(t, r.Finished())
	refused := make(chan error, 1)
	go func() {
		_, e := r.Sync()
		refused <- e
	}()

	select {
	case e := <-refused:
		assert.True(t, unavailable.Is(e))
	case <-time.After(time.Second):
		t.Fatal("sync blocked on a closed runner")
	}
}

func TestTriggerQueuedBeforeStartIsAnsweredOnClose(t *testing.T) {
	var setup atomic.Bool
	r := runner_tester.SetupProbe(t.Context(), &setup)
	response := make(chan *trigger.Result, 1)
	assert.NoError(t, r.Trigger(trigger.Request{Response: response}))
	r.Close()

	select {
	case v := <-response:
		assert.True(t, unavailable.Is(v.Error))
	case <-time.After(time.Second):
		t.Fatal("a trigger queued before start was never answered")
	}
}

func TestRunnerStartAfterCloseDoesNotRun(t *testing.T) {
	var setup atomic.Bool
	r := runner_tester.SetupProbe(t.Context(), &setup)
	r.Close()
	r.Start(t.Context())
	time.Sleep(100 * time.Millisecond)
	assert.False(t, setup.Load())

	select {
	case <-r.Finished():
	default:
		t.Fatal("never-started runner did not finish on close")
	}
}
