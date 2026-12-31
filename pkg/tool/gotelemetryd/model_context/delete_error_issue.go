package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) deleteErrorIssue(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ErrorIssue,
) (*mcp.CallToolResult, error) {
	if e := s.issue.Delete(x, uint(a.Identifier)); e != nil {
		return s.answer(x, e)
	}

	return response.Success("deleted")
}
