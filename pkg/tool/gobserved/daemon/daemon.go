package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
	"gorm.io/gorm"
)

type Daemon struct {
	inventory    *observability_instance.Inventory
	selection    *selection.Selection
	prometheus   *pool.Pool[observability_instance.Instance, *observability_instance.Instance, *instance_client.Client[face.PrometheusClient]]
	alertmanager *pool.Pool[observability_instance.Instance, *observability_instance.Instance, *instance_client.Client[face.AlertmanagerClient]]
	loki         *pool.Pool[observability_instance.Instance, *observability_instance.Instance, *instance_client.Client[face.LokiClient]]
	metric       *metric.Service
	log          *log.Service
	alert        *alert.Service
	overview     *overview.Service
	dashboards   *dashboard_set.Set
	modelContext *model_context.Server
	web          *web.Server
	database     *gorm.DB
	known        *store.Store
	verifier     *access_token.Verifier
	pooled       []*peer.Guard
	guards       []*peer.Guard
	clocks       []*operation_clock.Clock
	server       *server.Server
}
