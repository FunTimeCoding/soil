package log_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/log_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/log_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) labelNames(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.LabelNames,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.LabelNames(x, instance, a.MaximumAge)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		log_convert.LabelResult(v, int(a.Limit), int(a.Offset)),
	)
}
