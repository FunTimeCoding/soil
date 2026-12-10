package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) CreateTab(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.CreateTab,
) (*mcp.CallToolResult, error) {
	v, e := s.service.CreateTab(x, a.Locator)

	if e != nil {
		return s.captureDetail(x, e)
	}

	return response.SuccessAny(
		map[string]any{
			"tab_id": v.Identifier,
			"url":    v.Locator,
			"title":  v.Title,
			"ready":  v.Ready,
		},
	)
}
