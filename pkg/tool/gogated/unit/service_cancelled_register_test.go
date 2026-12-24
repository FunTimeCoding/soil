package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestCancelledCallerRegistersNoClient(t *testing.T) {
	b := base.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := b.Service().RegisterClient(
		x,
		register_client.NewFleetRequest("alfa", nil, []string{"bravo"}, nil),
	)
	exists, f := b.Store().ClientExists(t.Context(), "alfa")
	assert.NoError(t, f)
	assert.False(t, exists)
	assert.ErrorIs(t, e, context.Canceled)
}
