package log_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/log_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/log_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) logs(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Logs,
) (*mcp.CallToolResult, error) {
	if a.Query == "" {
		return response.Fail("query is required")
	}

	limit := int(a.Limit)

	if limit <= 0 {
		limit = constant.LogDefaultLimit
	}

	if limit > prometheusConstant.LokiMaximumLimit {
		limit = prometheusConstant.LokiMaximumLimit
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Logs(x, instance, a.Query, a.Start, a.End, limit)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(log_convert.LogResult(v, limit))
}
