package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/message_worker"
	"testing"
	"time"
)

func TestMessageWorkerCloseCancelsMessageInFlight(t *testing.T) {
	queue := make(chan *message.Reply, 1)
	entered := make(chan struct{})
	w := message_worker.New(
		queue,
		func(
			x context.Context,
			_ *message.Reply,
		) error {
			close(entered)
			<-x.Done()

			return x.Err()
		},
		logger.New(context.Background()),
		memory.New(),
	)
	w.Start()
	queue <- message.NewReply()
	<-entered
	closed := make(chan struct{})
	go func() {
		w.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Close waited on a message it should have cancelled")
	}
}
