package dashboard

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/grafana_connection"
)

func New(
	c face.GrafanaClient,
	g *peer.Guard,
	dashboards []*dashboard.Dashboard,
	settings *grafana_connection.Connection,
	l *logger.Logger,
) *Service {
	return &Service{
		client:     c,
		guard:      g,
		dashboards: dashboards,
		settings:   settings,
		logger:     l,
	}
}
