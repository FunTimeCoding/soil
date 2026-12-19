package log_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/log_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/log_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) labelValues(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.LabelValues,
) (*mcp.CallToolResult, error) {
	if a.Label == "" {
		return response.Fail("label is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.LabelValues(x, instance, a.Label, a.MaximumAge)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		log_convert.LabelResult(v, int(a.Limit), int(a.Offset)),
	)
}
