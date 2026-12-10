package alert

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alertmanager_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

type Service struct {
	pool       *pool.Pool[instance.Instance, *instance.Instance, *alertmanager_peered.Peered]
	prometheus *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered]
}
