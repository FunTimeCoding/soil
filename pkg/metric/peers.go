package metric

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/metric/peer_collector"
)

func (m *Metric) Peers(workers []face.Worker) {
	m.registry.MustRegister(peer_collector.New(workers))
}
