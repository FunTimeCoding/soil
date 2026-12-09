package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory/unit/silent_server"
	"testing"
)

func TestCancelledCallerNeverReachesDirectory(t *testing.T) {
	s := silent_server.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, s.Client().Reachable(x), context.Canceled)
	assert.False(t, s.Reached())
}

func TestHungUpCallerLeavesStalledDirectory(t *testing.T) {
	s := silent_server.New(t)
	x, cancel := context.WithCancel(t.Context())
	s.Stall(cancel)
	assert.ErrorIs(t, s.Client().Reachable(x), context.Canceled)
}
