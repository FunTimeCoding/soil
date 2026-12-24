package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/metric/peer_collector"
	"github.com/funtimecoding/soil/pkg/metric/unit/sourced_worker"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func TestPeerCollectorReadsAndClaimsSourcedPeer(t *testing.T) {
	e := memory.New()
	g := peer.New(
		"charlie",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		e,
	)
	defer g.Close()
	r := prometheus.NewRegistry()
	r.MustRegister(peer_collector.New([]face.Worker{sourced_worker.New(g)}))
	f := g.Do(
		t.Context(),
		func(context.Context) error { return not_found.New("model", "alfa") },
	)
	assert.True(t, not_found.Is(f))
	assert.Count(t, 0, e.Events())
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			r,
			constant.PeerReachableMetric,
			map[string]string{"peer": "charlie"},
		),
	)
}
