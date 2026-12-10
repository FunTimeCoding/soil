package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) RemoveChoiceSetChoice(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ChoiceSetChoice,
) (*mcp.CallToolResult, error) {
	if a.Name == "" || a.Choice == "" {
		return response.Fail("name and choice are required")
	}

	result, e := s.service.RemoveChoiceSetChoice(x, a.Name, a.Choice)

	if e != nil {
		return s.answerMessage(x, e, "choice not removed from choice set")
	}

	return response.SuccessAny(convert.ChoiceSet(result))
}
