package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SendDirectMessage(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SendDirectMessage,
) (*mcp.CallToolResult, error) {
	if a.Username == "" {
		return response.Fail("username is required")
	}

	if a.Message == "" {
		return response.Fail("message is required")
	}

	user, e := s.service.User(x, user_query.New().Name(a.Username))

	if not_found.Is(e) {
		return response.Fail("user not found: %s", a.Username)
	}

	if e != nil {
		return s.answer(x, e)
	}

	p, e := s.service.DirectMessage(x, user, a.Message)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{
			"id":          p.Id,
			"channel_id":  p.ChannelId,
			"to":          a.Username,
			"message":     p.Message,
			"create_time": formatMilli(p.CreateAt),
		},
	)
}
