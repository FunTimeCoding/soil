package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/opnsense/unit/opnsense_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestCancelledCallerNeverReachesOpnsense(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithSecure(),
		upstream_server.WithAnswer(`{"rows":[]}`),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := opnsense_tester.New(t, s.URL).Leases(x, "")
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}
