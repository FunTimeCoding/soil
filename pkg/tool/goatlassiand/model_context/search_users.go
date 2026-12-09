package model_context

import (
	"context"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) searchUsers(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	query, f := r.RequireString(generativeConstant.ParameterQuery)

	if f != nil {
		return response.Fail("query is required: %v", f)
	}

	users, g := s.service.SearchUsers(x, query)

	if g != nil {
		return s.answer(x, g)
	}

	return response.SuccessAny(convert.JiraUsers(users))
}
