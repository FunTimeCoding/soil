package alert_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/alert_tool/argument"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/silence_request"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) createSilence(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.CreateSilence,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.SetSilence(
		x,
		instance,
		silence_request.New(a.Alert, a.Matchers, a.Comment, a.Duration),
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.Success("silence created: %s", v)
}
