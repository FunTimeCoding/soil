package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) bumpDecision(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.BumpDecision,
) (*mcp.CallToolResult, error) {
	if e := s.decisions.Bump(x, uint(a.Identifier)); e != nil {
		return response.Answer(x, s.reporter, e)
	}

	return response.Success("marked as needed")
}
