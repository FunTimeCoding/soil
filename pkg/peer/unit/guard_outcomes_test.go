package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestGuardCountsOutcomesByClass(t *testing.T) {
	g := peer.New(
		"echo",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		memory.New(),
	)
	defer g.Close()
	answered := func(context.Context) error { return nil }
	refused := func(context.Context) error {
		return forbidden.Format("token lacks Sys.Audit")
	}
	nonsense := errors.New("answered nonsense")
	assert.FatalOnError(t, g.Attempt(t.Context(), answered))
	assert.True(t, forbidden.Is(g.Attempt(t.Context(), refused)))
	assert.ErrorIs(
		t,
		g.Attempt(t.Context(), func(context.Context) error { return nonsense }),
		nonsense,
	)
	assert.FatalOnError(t, g.Attempt(t.Context(), answered))
	assert.Any(
		t,
		map[string]uint64{"ok": 2, "forbidden": 1, "unclassified": 1},
		g.Outcomes(),
	)
}

func TestGuardCountsCallsAnsweredDuringOutage(t *testing.T) {
	g := peer.New(
		"foxtrot",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		memory.New(),
	)
	defer g.Close()
	call := func(context.Context) error { return outage_tester.RefusedDial() }
	assert.True(t, unavailable.Is(g.Attempt(t.Context(), call)))
	assert.True(t, unavailable.Is(g.Attempt(t.Context(), call)))
	assert.Any(t, map[string]uint64{"unavailable": 2}, g.Outcomes())
}

func TestGuardLeavesAbandonedCallUncounted(t *testing.T) {
	g := peer.New(
		"golf",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		memory.New(),
	)
	defer g.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(
		t,
		g.Attempt(x, func(y context.Context) error { return y.Err() }),
		context.Canceled,
	)
	assert.Any(t, map[string]uint64{}, g.Outcomes())
}
