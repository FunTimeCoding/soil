package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) addMember(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Member,
) (*mcp.CallToolResult, error) {
	result, e := s.service.AddMember(x, a.Name, a.Account)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(result)
}
