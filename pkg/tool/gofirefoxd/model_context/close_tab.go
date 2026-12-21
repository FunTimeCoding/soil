package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) CloseTab(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.CloseTab,
) (*mcp.CallToolResult, error) {
	if e := s.service.CloseTab(x, int(a.TabIdentifier)); e != nil {
		return s.answer(x, e)
	}

	return response.Success("tab closed")
}
