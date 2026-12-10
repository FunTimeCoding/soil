package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ShowSecret(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ShowSecret,
) (*mcp.CallToolResult, error) {
	result, e := s.service.Keys(x, a.Path)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(map[string]any{"path": a.Path, "keys": result})
}
