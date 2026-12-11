package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alertmanager_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web"
	"github.com/funtimecoding/soil/pkg/worker"
)

type Daemon struct {
	inventory    *instance.Inventory
	selection    *selection.Selection
	prometheus   *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered]
	alertmanager *pool.Pool[instance.Instance, *instance.Instance, *alertmanager_peered.Peered]
	metric       *metric.Service
	alert        *alert.Service
	dashboards   *dashboard_set.Set
	web          *web.Server
	pooled       []*peer.Guard
	guards       []*peer.Guard
	clocks       []*worker.Worker
}
