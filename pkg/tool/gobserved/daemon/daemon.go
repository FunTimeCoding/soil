package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alertmanager_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/loki_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
	"github.com/funtimecoding/soil/pkg/worker"
	"gorm.io/gorm"
)

type Daemon struct {
	inventory    *instance.Inventory
	selection    *selection.Selection
	prometheus   *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered]
	alertmanager *pool.Pool[instance.Instance, *instance.Instance, *alertmanager_peered.Peered]
	loki         *pool.Pool[instance.Instance, *instance.Instance, *loki_peered.Peered]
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
	clocks       []*worker.Worker
	server       *server.Server
}
