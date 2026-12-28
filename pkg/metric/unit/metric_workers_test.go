package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/metric/unit/ticking_worker"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestWorkersTimeNamedClockTicks(t *testing.T) {
	c := operation_clock.NewOnce(
		"delta",
		func(context.Context) []error { return nil },
		logger.New(t.Context()),
		memory.New(),
	)
	defer c.Close()
	m := metric.New()
	m.Workers([]face.Worker{c})
	c.Poll(t.Context())
	c.Poll(t.Context())
	assert.Integer(
		t,
		2,
		int(
			metric_tester.New(t).HistogramCount(
				m.Registry(),
				constant.ClockTickMetric,
			),
		),
	)
}

func TestWorkersFindWrappedClock(t *testing.T) {
	c := operation_clock.NewOnce(
		"echo",
		func(context.Context) []error { return nil },
		logger.New(t.Context()),
		memory.New(),
	)
	defer c.Close()
	m := metric.New()
	m.Workers([]face.Worker{ticking_worker.New(c)})
	c.Poll(t.Context())
	assert.Integer(
		t,
		1,
		int(
			metric_tester.New(t).HistogramCount(
				m.Registry(),
				constant.ClockTickMetric,
			),
		),
	)
}

func TestWorkersTimeGuardCalls(t *testing.T) {
	g := peer.New(
		"foxtrot",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	m := metric.New()
	m.Workers([]face.Worker{g})
	assert.NoError(
		t,
		g.Attempt(t.Context(), func(context.Context) error { return nil }),
	)
	assert.Integer(
		t,
		1,
		int(
			metric_tester.New(t).HistogramCount(
				m.Registry(),
				constant.PeerCallMetric,
			),
		),
	)
}

func TestWorkersLeaveRefusedCallsUntimed(t *testing.T) {
	g := peer.New(
		"golf",
		"http://server.test:8081",
		switchable_peer.New(),
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	m := metric.New()
	m.Workers([]face.Worker{g})
	assert.True(
		t,
		unavailable.Is(
			g.Attempt(
				t.Context(),
				func(context.Context) error { return outage_tester.RefusedDial() },
			),
		),
	)
	assert.True(
		t,
		unavailable.Is(
			g.Attempt(t.Context(), func(context.Context) error { return nil }),
		),
	)
	assert.Integer(
		t,
		1,
		int(
			metric_tester.New(t).HistogramCount(
				m.Registry(),
				constant.PeerCallMetric,
			),
		),
	)
}
