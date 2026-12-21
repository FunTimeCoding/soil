package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/worker/reply_consumer"
	"testing"
	"time"
)

func TestCancelledStartCancelsReplyInFlight(t *testing.T) {
	queue := make(chan *message.Reply, 1)
	entered := make(chan struct{})
	returned := make(chan struct{})
	w := reply_consumer.New(
		queue,
		func(
			x context.Context,
			_ *message.Reply,
		) error {
			close(entered)
			<-x.Done()
			close(returned)

			return x.Err()
		},
		logger.New(t.Context()),
		memory.New(),
	)
	defer w.Close()
	x, cancel := context.WithCancel(t.Context())
	w.Start(x)
	queue <- message.NewReply()
	<-entered
	cancel()

	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("the reply in flight outlived the context Start received")
	}
}
