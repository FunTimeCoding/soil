package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"
	"testing"
	"time"
)

func TestDaemonHandsItsSupervisorToLifecycle(t *testing.T) {
	workers := base.New(t, "alfa: sleep 60\n").Daemon().Workers()
	assert.Count(t, 1, workers)
	_, okay := workers[0].(*process_supervisor.Supervisor)
	assert.True(t, okay)
}

func TestWaitEndsWhenEveryProcessHasExited(t *testing.T) {
	done := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		goprocessd.AwaitStop(t.Context(), done)
		close(returned)
	}()
	close(done)

	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("the wait did not end when done closed")
	}
}
