package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) CloseTab(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.CloseTab,
) (*mcp.CallToolResult, error) {
	t, e := s.service.CloseTab(
		x,
		selector.New(a.TabIdentifier, a.Title, a.Locator),
	)

	if e != nil {
		return s.captureDetail(x, e)
	}

	return response.Success("closed tab: %s", t.Title)
}
