package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/funtimecoding/soil/pkg/chat/telegram/migrate"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"github.com/go-telegram/bot"
	"testing"
	"time"
)

func TestCancelledCallerSendsNothingToTelegram(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"ok":true,"result":{}}`),
	)
	c, e := telegram.New("alfa:bravo", nil, nil, bot.WithServerURL(s.URL))
	assert.NoError(t, e)
	t.Cleanup(c.Close)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, c.SendMessage(x, 1, "charlie"), context.Canceled)
	assert.Integer(t, 0, s.Count())
}

func TestUpdateIsReceivedAndRemembered(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(
			`{"ok":true,"result":[{"update_id":1,"message":{"message_id":2,"date":1,"chat":{"id":-100,"title":"delta"},"from":{"id":7,"username":"echo"},"text":"foxtrot"}}]}`,
		),
	)
	m := lite.NewMemory()
	migrate.AutoMigrate(m)
	received := make(chan *message.Message, 1)
	c, e := telegram.New(
		"alfa:bravo",
		m,
		func(_ context.Context, v *message.Message) {
			select {
			case received <- v:
			default:
			}
		},
		bot.WithServerURL(s.URL),
	)
	assert.NoError(t, e)
	t.Cleanup(c.Close)
	c.Start(t.Context())

	select {
	case v := <-received:
		assert.String(t, "foxtrot", v.Text)
		assert.String(t, "echo", v.Sender)
	case <-time.After(5 * time.Second):
		t.Fatal("no update was received")
	}

	h, f := c.Channel(t.Context(), "delta")
	assert.NoError(t, f)
	assert.FatalNotNil(t, h)
}

func TestStartedClientEndsWithItsContext(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"ok":true,"result":[]}`),
	)
	c, e := telegram.New("alfa:bravo", nil, nil, bot.WithServerURL(s.URL))
	assert.NoError(t, e)
	x, cancel := context.WithCancel(t.Context())
	c.Start(x)
	cancel()
	closed := make(chan struct{})
	go func() {
		c.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("the client outlived its context")
	}
}
