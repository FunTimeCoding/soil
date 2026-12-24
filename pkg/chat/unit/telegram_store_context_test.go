package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/unit/store_tester"
	"testing"
)

func TestCancelledCallerSavesNoChannel(t *testing.T) {
	s := store_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, s.SaveChannel(x, -100, "delta"), context.Canceled)
	assert.Count(t, 0, s.MustChannels(t.Context()))
}
