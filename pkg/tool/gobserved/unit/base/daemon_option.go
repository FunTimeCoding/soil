package base

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"path/filepath"
)

func (s *Server) daemonOption() *option.Observe {
	result := option.New()
	result.Inventory = s.Inventory()
	result.Dashboards[constant.FixtureInstance] = s.Dashboards()
	result.Grafana = func(*observability_instance.Instance) face.GrafanaClient { return s.Client }
	result.Prometheus = s.prometheus
	result.Alertmanager = s.alertmanager
	result.Loki = s.loki
	result.LitePath = filepath.Join(s.t.TempDir(), "observe.db")

	if s.Metric != nil {
		result.Clock = s.Metric.Clock
	}

	return result
}
