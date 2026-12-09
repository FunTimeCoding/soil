package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) modifyUser(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ModifyUser,
) (*mcp.CallToolResult, error) {
	result, e := s.service.ModifyUser(x, a.Account, a.Name, a.Surname, a.Mail)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(result)
}
