package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) getDashboard(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Dashboard,
) (*mcp.CallToolResult, error) {
	if a.Identifier == "" {
		return response.Fail("identifier is required")
	}

	d, e := s.dashboardService(x)

	if e != nil {
		return s.answer(x, e)
	}

	p, e := d.Dashboard(x, a.Identifier)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Detail(p))
}
