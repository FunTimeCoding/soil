package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) deleteClient(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Identifier,
) (*mcp.CallToolResult, error) {
	if _, e := s.service.Client(x, a.Identifier); e != nil {
		return s.answer(x, e)
	}

	if e := s.service.DeleteClient(x, a.Identifier); e != nil {
		return s.answer(x, e)
	}

	return response.Success(fmt.Sprintf("deleted client: %s", a.Identifier))
}
