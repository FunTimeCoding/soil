package instance

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/grafana_connection"
)

type Instance struct {
	Name         string                         `yaml:"name"`
	Prometheus   *connection.Connection         `yaml:"prometheus"`
	Alertmanager *connection.Connection         `yaml:"alertmanager"`
	Grafana      *grafana_connection.Connection `yaml:"grafana"`
}
