package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assistant/connection"
	"github.com/funtimecoding/soil/pkg/assistant/message"
	"github.com/funtimecoding/soil/pkg/assistant/unit/assistant_server"
	"github.com/funtimecoding/soil/pkg/assistant/unit/assistant_tester"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"testing"
	"time"
)

func TestCancelledServeEndsWithoutClose(t *testing.T) {
	f := assistant_server.New(t)
	c := connection.New(
		f.Host(),
		"alfa",
		func(context.Context, *message.Message) {},
	)
	defer c.Close()
	assert.NoError(t, c.Open(t.Context()))
	x, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- c.Serve(x) }()
	assert.Signalled(t, f.Subscribed())
	cancel()

	select {
	case e := <-ended:
		assert.ErrorIs(t, e, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("Serve outlived its context")
	}
}

func TestLargeEventReachesSubscriber(t *testing.T) {
	f := assistant_server.New(t)
	received := make(chan *message.Message, 8)
	c := assistant_tester.Listener(t.Context(), f, memory.New(), received)
	c.Start(t.Context())
	defer c.Close()
	assert.Signalled(t, f.Subscribed())
	f.EmitPadded("calendar_changed", 64<<10)
	assert.String(
		t,
		"calendar_changed",
		assert.Signalled(t, received).Event.Type,
	)
}
