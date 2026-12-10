package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"time"
)

func New() *Observe {
	return &Observe{
		Dashboards: map[string][]*dashboard.Dashboard{},
		Clock:      time.Now,
		Grafana:    BuildGrafana,
		Prometheus: BuildPrometheus,
	}
}
