package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_client"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/mock_client"
)

func (s *Server) Clocked() (*model_context_client.Client, *mock_client.Client) {
	s.t.Helper()
	result := s.Tools()
	result.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "alfa"},
	)

	return result, s.Metric.Alfa()
}
