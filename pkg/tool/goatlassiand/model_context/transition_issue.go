package model_context

import (
	"context"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) transitionIssue(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	key, f := r.RequireString(generativeConstant.ParameterKey)

	if f != nil {
		return response.Fail("key is required: %v", f)
	}

	transition, g := r.RequireString(constant.TransitionIdentifier)

	if g != nil {
		return response.Fail("transition_identifier is required: %v", g)
	}

	if h := s.service.Transition(x, key, transition); h != nil {
		return s.answer(x, h)
	}

	return response.Success("transition applied")
}
