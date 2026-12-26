package option

import (
	grafanaFace "github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Observe struct {
	option.Web
	Metric          option.Web
	Inventory       *observability_instance.Inventory
	PostgresLocator string
	LitePath        string
	Dashboards      map[string][]*dashboard.Dashboard
	Clock           func() time.Time
	Grafana         func(*observability_instance.Instance) grafanaFace.GrafanaClient
	Prometheus      func(*observability_instance.Instance) (face.PrometheusClient, error)
	Alertmanager    func(*observability_instance.Instance) (face.AlertmanagerClient, error)
	Loki            func(*observability_instance.Instance) (face.LokiClient, error)
}
