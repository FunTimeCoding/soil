package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) Download(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Download,
) (*mcp.CallToolResult, error) {
	v, e := s.service.Download(
		x,
		selector.New(a.TabIdentifier, a.Title, a.Locator),
		a.Name,
	)

	if e != nil {
		return s.captureDetail(x, e)
	}

	return response.SuccessAny(
		map[string]any{
			"path":       v.Path,
			"tab":        v.Title,
			"size":       v.Size,
			"media_type": v.MediaType,
		},
	)
}
