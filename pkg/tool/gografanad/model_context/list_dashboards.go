package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/convert"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) listDashboards(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	l, e := s.service.Dashboards(x)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Listings(l))
}
