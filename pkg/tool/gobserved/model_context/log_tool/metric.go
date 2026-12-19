package log_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/log_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/log_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) metric(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Metric,
) (*mcp.CallToolResult, error) {
	if a.Query == "" {
		return response.Fail("query is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Metric(x, instance, a.Query)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		log_convert.MetricResult(v, int(a.Limit), int(a.Offset)),
	)
}
