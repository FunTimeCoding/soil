package alert

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alertmanager_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func New(
	a *pool.Pool[instance.Instance, *instance.Instance, *alertmanager_peered.Peered],
	p *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered],
) *Service {
	return &Service{pool: a, prometheus: p}
}
