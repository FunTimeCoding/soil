package option

import (
	metric "github.com/funtimecoding/soil/pkg/prometheus/face"
	concern "github.com/funtimecoding/soil/pkg/service_concern/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Dashboard struct {
	option.Web
	Metric          option.Web
	Board           *board_definition.Definition
	PostgresLocator string
	LitePath        string
	Prometheus      func() metric.PrometheusClient
	Concern         func() concern.ConcernClient
}
