package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) GetIssueTagValues(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.GetIssueTagValues,
) (*mcp.CallToolResult, error) {
	if a.Identifier == "" {
		return response.Fail("identifier is required")
	}

	if a.Tag == "" {
		return response.Fail("tag is required")
	}

	result, e := s.service.IssueTagValues(x, a.Identifier, a.Tag, a.Limit)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(result)
}
