package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) getStatus(
	x context.Context,
	_ mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	status, e := s.service.Status(x)

	if e != nil {
		return s.answer(x, e)
	}

	totalRecords := status.Total
	lastPoll := s.service.LastPoll()

	if lastPoll.IsZero() {
		return response.Success(
			"Total records: %d\nLast poll: never",
			totalRecords,
		)
	}

	return response.Success(
		"Total records: %d\nLast poll: %s",
		totalRecords,
		lastPoll.Format(constant.DateFormat),
	)
}
