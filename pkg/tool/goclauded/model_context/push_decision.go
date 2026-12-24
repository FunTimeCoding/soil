package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) pushDecision(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.PushDecision,
) (*mcp.CallToolResult, error) {
	d, e := s.decisions.PushDecision(
		x,
		a.Session,
		a.Prompt,
		a.DefaultAction,
		a.Options,
		a.Frames,
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{"identifier": d.Identifier, "state": d.State},
	)
}
