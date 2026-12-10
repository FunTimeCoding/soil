package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestCancelledCallerNeverReachesNetBox(t *testing.T) {
	s := upstream_server.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	e := netbox_tester.New(t, s.URL).DeleteJournalEntry(x, 9)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}

func TestCancelledCallerNeverReachesNetBoxThroughRequester(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{"results":[]}`))
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := netbox_tester.New(t, s.URL).ChoiceSets(x)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}
