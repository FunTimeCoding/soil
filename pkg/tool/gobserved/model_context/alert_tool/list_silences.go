package alert_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/alert_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/alert_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) listSilences(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListSilences,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Silences(x, instance, a.Expired, a.Filter)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		alert_convert.SilenceResult(v, int(a.Limit), int(a.Offset)),
	)
}
