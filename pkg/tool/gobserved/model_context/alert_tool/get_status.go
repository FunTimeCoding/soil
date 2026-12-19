package alert_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/alert_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/alert_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) getStatus(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.GetStatus,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Status(x, instance)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(alert_convert.Status(v, a.IncludeConfiguration))
}
