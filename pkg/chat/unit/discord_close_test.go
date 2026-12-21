package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_client_tester"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_server"
	"testing"
	"time"
)

func TestCloseReturnsTwiceWhileRequestIsHeld(t *testing.T) {
	asked := make(chan struct{})
	release := make(chan struct{})
	s := discord_server.New(t, discord_server.WithHeldSelf(asked, release))
	c := discord_client_tester.New(t).Client(s.URL)
	held := make(chan error, 1)
	t.Cleanup(
		func() {
			close(release)
			assert.ErrorIs(t, <-held, context.Canceled)
		},
	)
	go func() {
		_, e := c.Me(t.Context())
		held <- e
	}()
	<-asked

	for range 2 {
		closed := make(chan struct{})
		go func() {
			c.Close()
			close(closed)
		}()

		select {
		case <-closed:
		case <-time.After(time.Second):
			t.Fatal("Close waited for the held request")
		}
	}
}
