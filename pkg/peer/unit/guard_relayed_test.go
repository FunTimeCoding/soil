package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/relayed"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestRelayedAnswerLeavesPeerUp(t *testing.T) {
	r := memory.New()
	g := peer.New(
		"lima",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		r,
	)
	defer g.Close()
	calls := 0
	call := func(context.Context) error {
		calls++

		return outage_tester.New(t).Relayed()
	}
	e := g.Attempt(t.Context(), call)
	assert.True(t, relayed.Is(e))
	assert.True(t, unavailable.Is(e))
	assert.FatalOnError(t, g.Unavailable())
	assert.True(t, relayed.Is(g.Do(t.Context(), call)))
	assert.Integer(t, 2, calls)
	assert.FatalOnError(t, g.Unavailable())
	assert.Count(t, 0, r.Events())
	assert.Any(t, map[string]uint64{"unavailable": 2}, g.Outcomes())
}
