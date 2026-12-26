package dashboard

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/grafana_connection"
	"sync/atomic"
)

type Service struct {
	client     face.GrafanaClient
	guard      *peer.Guard
	dashboards []*dashboard.Dashboard
	settings   *grafana_connection.Connection
	instance   string
	paired     bool
	logger     *logger.Logger
	applied    atomic.Bool
}
