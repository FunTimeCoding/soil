package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SearchItems(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SearchItems,
) (*mcp.CallToolResult, error) {
	result, e := s.service.SearchItems(x, a.Q, a.Types, a.Page, a.PageSize)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(result)
}
