package model_context

import (
	"context"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) searchPages(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	query, f := r.RequireString(generativeConstant.ParameterQuery)

	if f != nil {
		return response.Fail("query is required: %v", f)
	}

	result, g := s.service.SearchPages(x, query)

	if g != nil {
		return s.answer(x, g)
	}

	return response.SuccessAny(result)
}
