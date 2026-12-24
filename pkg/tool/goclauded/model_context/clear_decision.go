package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) clearDecision(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ClearDecision,
) (*mcp.CallToolResult, error) {
	if a.Understanding == "" {
		return response.Fail(
			"clearing a decision records what you understood - say it in one line",
		)
	}

	if e := s.decisions.Clear(
		x,
		uint(a.Identifier),
		a.Understanding,
		a.Heard,
	); e != nil {
		return response.Answer(x, s.reporter, e)
	}

	return response.Success("cleared")
}
