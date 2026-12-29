package concern_overview

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/peer"
	metric "github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/service_concern/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
)

func New(
	p metric.PrometheusClient,
	g *peer.Guard,
	c face.ConcernClient,
	n *notifier.Notifier,
) *Service {
	return &Service{
		prometheus: p,
		guard:      g,
		concern:    c,
		notifier:   n,
		board:      concern_board.New(),
	}
}
