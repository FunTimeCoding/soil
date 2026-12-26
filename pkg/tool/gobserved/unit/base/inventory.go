package base

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (s *Server) Inventory() *observability_instance.Inventory {
	s.t.Helper()
	var result []observability_instance.Instance

	if !s.skipGrafana {
		i := observability_instance.New(constant.FixtureInstance)
		i.Grafana = s.Grafana
		result = append(result, *i)
	}

	if s.Metric != nil {
		result = append(result, s.Metric.Inventory().Instances...)
	}

	if s.Alert != nil {
		result = append(result, s.Alert.Inventory().Instances...)
	}

	if s.Log != nil {
		result = append(result, s.Log.Inventory().Instances...)
	}

	return inventory.New[observability_instance.Instance](result...)
}
