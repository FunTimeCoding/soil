package model_context

import (
	"context"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SearchIssueEvents(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SearchIssueEvents,
) (*mcp.CallToolResult, error) {
	if a.Identifier == "" {
		return response.Fail("identifier is required")
	}

	result, e := s.service.IssueEvents(
		x,
		a.Identifier,
		a.Query,
		a.Limit,
		a.Cursor,
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{
			constant.EventsKey:    result.Items,
			errorsConstant.Cursor: result.Next,
		},
	)
}
