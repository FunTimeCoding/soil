package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) getJob(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	identifier, e := r.RequireString(constant.Identifier)

	if e != nil {
		return response.Fail("id is required: %v", e)
	}

	result, f := s.service.Job(x, identifier)

	if f != nil {
		return s.answer(x, f)
	}

	return response.SuccessAny(result)
}
