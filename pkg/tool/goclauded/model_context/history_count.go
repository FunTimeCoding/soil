package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) historyCount(
	x context.Context,
	_ mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	_, e := s.resolveCaller(x, constant.HistoryCount)

	if e != nil {
		return s.answer(x, e)
	}

	count, e := s.event.CountEvents(x)

	if e != nil {
		return s.answer(x, e)
	}

	return response.Success(fmt.Sprintf("%d events", count))
}
