package peer_collector

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(workers []face.Worker) *Collector {
	result := &Collector{
		reachable: prometheus.NewDesc(
			constant.PeerReachableMetric,
			constant.PeerReachableHelp,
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
		detached: prometheus.NewDesc(
			constant.PeerDetachedMetric,
			constant.PeerDetachedHelp,
			[]string{constant.PeerLabel},
			nil,
		),
	}

	for _, w := range workers {
		var v any = w

		if s, okay := w.(face.PeerSource); okay {
			v = s.Peer()
		}

		if p, okay := v.(face.Peer); okay {
			result.peers = append(result.peers, p)
		}

		if c, okay := v.(face.PeerClaim); okay {
			c.Claim()
		}
	}

	return result
}
