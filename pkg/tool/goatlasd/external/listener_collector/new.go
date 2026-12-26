package listener_collector

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
)

func New(
	c face.KubernetesClient,
	g *peer.Guard,
	l *logger.Logger,
) *Collector {
	return &Collector{kubernetes: c, guard: g, logger: l}
}
