package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/peer/unit/supervised_peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestCancelledStartStopsGuardProbing(t *testing.T) {
	p := switchable_peer.New()
	p.Fail(outage_tester.RefusedDial())
	g := peer.New(
		"golf",
		"http://server.test:8080",
		p,
		logger.New(t.Context()),
		memory.New(),
	).WithBackoff(time.Millisecond, time.Millisecond)
	x, cancel := context.WithCancel(t.Context())
	g.Start(x)
	t.Cleanup(g.Close)
	assert.True(
		t,
		unavailable.Is(
			g.Do(
				t.Context(),
				func(context.Context) error { return outage_tester.RefusedDial() },
			),
		),
	)
	assert.Eventually(t, func() bool { return p.Probes() > 0 })
	cancel()
	time.Sleep(20 * time.Millisecond)
	stopped := p.Probes()
	time.Sleep(20 * time.Millisecond)
	assert.Integer(t, stopped, p.Probes())
}

func TestNeverStartedGuardCloses(t *testing.T) {
	g := peer.New(
		"hotel",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(t.Context()),
		memory.New(),
	)
	g.Close()
}

func TestCancelledStartEndsSupervisor(t *testing.T) {
	h := connection_supervisor.New(
		"india",
		supervised_peer.New(),
		logger.New(t.Context()),
		memory.New(),
	)
	x, cancel := context.WithCancel(t.Context())
	h.Start(x)
	t.Cleanup(h.Close)
	cancel()
	assert.Signalled(t, h.Done())
}
