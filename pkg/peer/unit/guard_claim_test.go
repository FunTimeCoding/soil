package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/peer/unit/supervised_peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"testing"
	"time"
)

func TestClaimedGuardReportsOnlyFaultRefusals(t *testing.T) {
	r := memory.New()
	g := peer.New(
		"kilo",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		r,
	)
	defer g.Close()
	g.Claim()
	expected := g.Do(
		t.Context(),
		func(context.Context) error { return not_found.New("model", "alfa") },
	)
	assert.True(t, not_found.Is(expected))
	assert.Count(t, 0, r.Events())
	fault := g.Do(
		t.Context(),
		func(context.Context) error { return errors.New("decode failed") },
	)
	assert.Error(t, fault)
	assert.Count(t, 1, r.Events())
}

func TestUnclaimedGuardReportsEveryRefusal(t *testing.T) {
	r := memory.New()
	g := peer.New(
		"lima",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		r,
	)
	defer g.Close()
	e := g.Do(
		t.Context(),
		func(context.Context) error { return not_found.New("model", "alfa") },
	)
	assert.True(t, not_found.Is(e))
	assert.Count(t, 1, r.Events())
}

func TestClaimedSupervisorReportsOnlyFaultRefusals(t *testing.T) {
	p := supervised_peer.New()
	p.Refuse(not_found.New("model", "alfa"))
	r := memory.New()
	h := connection_supervisor.New(
		"mike",
		p,
		logger.New(context.Background()),
		r,
	).WithBackoff(time.Millisecond, 4*time.Millisecond)
	h.Claim()
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, p.Served())
	assert.Count(t, 0, r.Events())
}
