package peer_collector

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	peers     []face.Peer
	reachable *prometheus.Desc
	calls     *prometheus.Desc
	dialed    *prometheus.Desc
	detached  *prometheus.Desc
}
