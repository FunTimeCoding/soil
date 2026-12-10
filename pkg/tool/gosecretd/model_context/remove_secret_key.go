package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) RemoveSecretKey(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.RemoveSecretKey,
) (*mcp.CallToolResult, error) {
	result, e := s.service.Remove(x, a.Path, a.Key)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(map[string]any{"path": a.Path, "keys": result})
}
