package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) addTurn(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.AddTurn,
) (*mcp.CallToolResult, error) {
	_, e := s.decisions.AddTurn(
		x,
		uint(a.Identifier),
		constant.AuthorSession,
		a.Content,
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.Success("turn added")
}
