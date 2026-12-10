package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) execute(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	target, e := r.RequireString(constant.Target)

	if e != nil {
		return response.Fail("target is required: %v", e)
	}

	function, f := r.RequireString(constant.Function)

	if f != nil {
		return response.Fail("function is required: %v", f)
	}

	identifier, g := s.service.Execute(
		x,
		target,
		function,
		r.GetStringSlice(constant.Arguments, nil),
	)

	if g != nil {
		return s.answer(x, g)
	}

	return response.SuccessAny(
		map[string]string{constant.Identifier: identifier},
	)
}
