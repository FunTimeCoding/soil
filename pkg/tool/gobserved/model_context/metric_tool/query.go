package metric_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/metric_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) query(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Query,
) (*mcp.CallToolResult, error) {
	if a.Query == "" {
		return response.Fail("query is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Query(x, instance, a.Query)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		metric_convert.QueryResult(v, int(a.Limit), int(a.Offset)),
	)
}
