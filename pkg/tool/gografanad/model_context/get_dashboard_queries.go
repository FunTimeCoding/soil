package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) getDashboardQueries(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Dashboard,
) (*mcp.CallToolResult, error) {
	if a.Identifier == "" {
		return response.Fail("identifier is required")
	}

	q, e := s.service.Queries(x, a.Identifier)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.PanelQueries(q))
}
