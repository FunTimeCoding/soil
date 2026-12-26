package dashboard

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func New(
	c face.GrafanaClient,
	g *peer.Guard,
	dashboards []*dashboard.Dashboard,
	i *observability_instance.Instance,
	l *logger.Logger,
) *Service {
	return &Service{
		client:     c,
		guard:      g,
		dashboards: dashboards,
		settings:   i.Grafana,
		instance:   i.Name,
		paired:     i.Prometheus != nil,
		logger:     l,
	}
}
