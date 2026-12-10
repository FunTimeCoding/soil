package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) listDashboards(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	d, e := s.dashboardService(x)

	if e != nil {
		return s.answer(x, e)
	}

	l, e := d.Dashboards(x)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Listings(l))
}
