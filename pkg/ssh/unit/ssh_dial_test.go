package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/ssh"
	"github.com/funtimecoding/soil/pkg/ssh/ssh_server"
	"github.com/funtimecoding/soil/pkg/ssh/unit/silent_server"
	"testing"
	"time"
)

func TestCancelledDialEndsHandshake(t *testing.T) {
	s := silent_server.New(t)
	c := ssh.New("alfa", "127.0.0.1", false, ssh.WithPassword("secret")).
		WithPort(s.Port)
	defer c.Close()
	x, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	ended := make(chan error, 1)
	go func() { ended <- c.Dial(x) }()

	select {
	case e := <-ended:
		assert.ErrorIs(t, e, context.DeadlineExceeded)
	case <-time.After(2 * time.Second):
		t.Fatal("Dial outlived its context")
	}
}

func TestDialOnConnectedClientConnectsOnce(t *testing.T) {
	s := ssh_server.New(t)
	c := s.Dial()
	assert.NoError(t, c.Dial(t.Context()))
	assert.Integer(t, 1, s.Opened())
}
