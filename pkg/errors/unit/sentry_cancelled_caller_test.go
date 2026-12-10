package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unit/sentry_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestCancelledCallerNeverReachesSentry(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{}`))
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := sentry_tester.New(t).Client(s.URL).Whoami(x)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}
