package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/metric/peer_collector"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
)

func TestPeerHostNamesHostAlone(t *testing.T) {
	l := logger.New(t.Context())
	var workers []face.Worker

	for name, address := range map[string]string{
		"alfa":    "https://user:secret@Server.Test:8443/path?token=x",
		"bravo":   "192.0.2.1:9000",
		"charlie": "server.test",
		"delta":   "",
	} {
		g := peer.New(name, address, switchable_peer.New(), l, memory.New())
		t.Cleanup(g.Close)
		workers = append(workers, g)
	}

	r := prometheus.NewRegistry()
	r.MustRegister(peer_collector.New(workers))
	assert.FatalOnError(
		t,
		testutil.GatherAndCompare(
			r,
			strings.NewReader(
				`
# HELP peer_host Where a guarded peer is dialed: the host of its address
# TYPE peer_host gauge
peer_host{host="192.0.2.1",peer="bravo"} 1
peer_host{host="server.test",peer="alfa"} 1
peer_host{host="server.test",peer="charlie"} 1
`,
			),
			constant.PeerHostMetric,
		),
	)
}
