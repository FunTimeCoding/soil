package peer_collector

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(workers []face.Worker) *Collector {
	result := &Collector{
		up: prometheus.NewDesc(
			constant.PeerUpMetric,
			constant.PeerUpHelp,
			[]string{constant.PeerLabel},
			nil,
		),
		calls: prometheus.NewDesc(
			constant.PeerCallsMetric,
			constant.PeerCallsHelp,
			[]string{constant.PeerLabel, constant.ClassLabel},
			nil,
		),
		dialed: prometheus.NewDesc(
			constant.PeerHostMetric,
			constant.PeerHostHelp,
			[]string{constant.PeerLabel, constant.HostLabel},
			nil,
		),
	}

	for _, w := range workers {
		if p, okay := w.(face.Peer); okay {
			result.peers = append(result.peers, p)
		}

		if c, okay := w.(face.PeerClaim); okay {
			c.Claim()
		}
	}

	return result
}
