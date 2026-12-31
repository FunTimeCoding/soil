package model_context

import (
	"context"
	markResponse "github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) getErrorIssue(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ErrorIssue,
) (*mcp.CallToolResult, error) {
	result, e := s.issue.Issue(x, uint(a.Identifier))

	if e != nil {
		return s.answer(x, e)
	}

	return markResponse.SuccessAny(response.NewIssueDetail(result))
}
