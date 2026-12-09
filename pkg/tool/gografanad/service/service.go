package service

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
	"sync/atomic"
)

type Service struct {
	client     face.GrafanaClient
	guard      *peer.Guard
	dashboards []*dashboard.Dashboard
	logger     *logger.Logger
	applied    atomic.Bool
}
