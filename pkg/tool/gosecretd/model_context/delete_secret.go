package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) DeleteSecret(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.DeleteSecret,
) (*mcp.CallToolResult, error) {
	if e := s.service.Delete(x, a.Path); e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(map[string]any{"path": a.Path, "deleted": true})
}
