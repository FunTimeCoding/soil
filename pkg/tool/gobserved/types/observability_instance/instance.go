package observability_instance

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/grafana_connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/prometheus_connection"
)

type Instance struct {
	Name         string                            `yaml:"name"`
	Prometheus   *prometheus_connection.Connection `yaml:"prometheus"`
	Alertmanager *connection.Connection            `yaml:"alertmanager"`
	Grafana      *grafana_connection.Connection    `yaml:"grafana"`
	Loki         *connection.Connection            `yaml:"loki"`
}
