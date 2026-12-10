package model_context

import (
	"context"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SearchEvents(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SearchEvents,
) (*mcp.CallToolResult, error) {
	result, e := s.service.SearchEvents(
		x,
		a.Query,
		a.Project,
		a.Limit,
		a.Cursor,
	)

	if not_found.Is(e) {
		return response.Fail(e.Error())
	}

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
