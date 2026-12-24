package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/metric/peer_collector"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func TestPeerCollectorReadsGuardsAtScrape(t *testing.T) {
	l := logger.New(context.Background())
	up := peer.New(
		"alfa",
		"http://server.test:8080",
		switchable_peer.New(),
		l,
		memory.New(),
	)
	defer up.Close()
	down := peer.New(
		"bravo",
		"http://server.test:8081",
		switchable_peer.New(),
		l,
		memory.New(),
	)
	defer down.Close()
	r := prometheus.NewRegistry()
	r.MustRegister(peer_collector.New([]face.Worker{up, down}))
	refused := up.Attempt(
		t.Context(),
		func(context.Context) error {
			return forbidden.Format("token lacks Sys.Audit")
		},
	)
	assert.True(t, forbidden.Is(refused))
	dropped := down.Attempt(
		t.Context(),
		func(context.Context) error { return outage_tester.RefusedDial() },
	)
	assert.True(t, unavailable.Is(dropped))
	o := metric_tester.New(t)
	assert.Float(
		t,
		1,
		o.Sample(
			r,
			constant.PeerReachableMetric,
			map[string]string{"peer": "alfa"},
		),
	)
	assert.Float(
		t,
		0,
		o.Sample(
			r,
			constant.PeerReachableMetric,
			map[string]string{"peer": "bravo"},
		),
	)
	assert.Float(
		t,
		1,
		o.Sample(
			r,
			constant.PeerCallsMetric,
			map[string]string{"peer": "alfa", "class": "forbidden"},
		),
	)
	assert.Float(
		t,
		1,
		o.Sample(
			r,
			constant.PeerCallsMetric,
			map[string]string{"peer": "bravo", "class": "unavailable"},
		),
	)
}
