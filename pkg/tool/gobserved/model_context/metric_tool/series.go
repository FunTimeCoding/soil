package metric_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/metric_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) series(
	x context.Context,
	_ mcp.CallToolRequest,
	_ argument.Series,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Series(x, instance)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(metric_convert.TSDB(v))
}
