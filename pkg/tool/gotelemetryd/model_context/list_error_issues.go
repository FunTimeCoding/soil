package model_context

import (
	"context"
	markResponse "github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) listErrorIssues(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	result, e := s.issue.Issues(x)

	if e != nil {
		return s.answer(x, e)
	}

	return markResponse.SuccessAny(response.NewIssueSlice(result))
}
