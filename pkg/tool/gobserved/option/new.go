package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"time"
)

func New() *Observe {
	return &Observe{
		Authorization: client.OptionalEnvironment(),
		Dashboards:    map[string][]*dashboard.Dashboard{},
		Clock:         time.Now,
		Grafana:       BuildGrafana,
		Prometheus:    BuildPrometheus,
		Loki:          BuildLoki,
	}
}
