package metric_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/metric_tool/argument"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) metricDirectory(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.MetricDirectory,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Directory(x, instance)

	if e != nil {
		return s.answer(x, e)
	}

	if a.Job == "" {
		return response.SuccessAny(metric_convert.DirectorySummary(v))
	}

	var chosen []*target.Target

	for _, t := range v.Targets {
		if t.Job == a.Job && (a.Namespace == "" || t.Namespace == a.Namespace) {
			chosen = append(chosen, t)
		}
	}

	return response.SuccessAny(metric_convert.Targets(chosen))
}
