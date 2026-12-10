package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_client"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/mock_client"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
)

func (s *Server) Clocked() (*model_context_client.Client, *mock_client.Client) {
	s.t.Helper()
	s.withoutGrafana = true
	s.Metric = metric_tester.New(
		s.t,
		metric_tester.WithReporter(s.Reporter),
		metric_tester.WithInstances("alfa", "bravo"),
		metric_tester.WithClock(clock_tester.Window),
	)
	result := s.Tools()
	result.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "alfa"},
	)

	return result, s.Metric.Alfa()
}
