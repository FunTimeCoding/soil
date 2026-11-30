package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SendDirectMessage(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SendDirectMessage,
) (*mcp.CallToolResult, error) {
	user, e := parseIdentifier("user_id", a.UserIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	if a.Message == "" {
		return response.Fail("message is required")
	}

	result, f := s.service.DirectMessage(x, user, a.Message)

	if f != nil {
		return s.answer(x, f)
	}

	return response.SuccessAny(discordResponse.NewMessage(result))
}
