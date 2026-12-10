package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) Wake(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Wake,
) (*mcp.CallToolResult, error) {
	t, e := s.service.Wake(x, selector.New(a.TabIdentifier, a.Title, a.Locator))

	if e != nil {
		return s.captureDetail(x, e)
	}

	return response.Success("woke tab: %s", t.Title)
}
