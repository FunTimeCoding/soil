package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/mock_worker"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"testing"
	"time"
)

func TestServeServesWhileRootIsLive(t *testing.T) {
	x, cancel := context.WithCancel(t.Context())
	served := make(chan struct{})
	go func() {
		lifecycle.New(nil).Serve(x)
		close(served)
	}()

	select {
	case <-served:
		t.Fatal("returned while the root was live")
	case <-time.After(50 * time.Millisecond):
	}

	cancel()
	<-served
}

func TestServeClosesWhenRootIsCancelled(t *testing.T) {
	var log []string
	x, cancel := context.WithCancel(t.Context())
	cancel()
	lifecycle.New(logger.New(context.Background())).
		WithWorker(mock_worker.New("a", &log)).
		WithWorker(mock_worker.New("b", &log)).
		Serve(x)
	assert.Strings(t, []string{"start:a", "start:b", "stop:b", "stop:a"}, log)
}
