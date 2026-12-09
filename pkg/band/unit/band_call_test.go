package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/band"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestCancelledCallerNeverReachesBand(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(constant.FixtureRedirection),
	)
	c := band.New(s.URL, "alfa", "bravo")
	defer c.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := c.Redirection(x)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}
