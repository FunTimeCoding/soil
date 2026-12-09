package service

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
)

func New(
	c face.GrafanaClient,
	g *peer.Guard,
	dashboards []*dashboard.Dashboard,
	l *logger.Logger,
) *Service {
	return &Service{client: c, guard: g, dashboards: dashboards, logger: l}
}
