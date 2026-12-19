package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) GetUserProfile(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.GetUserProfile,
) (*mcp.CallToolResult, error) {
	if a.UserIdentifier == "" {
		return response.Fail("user_id is required")
	}

	u, e := s.service.User(x, user_query.New().Identifier(a.UserIdentifier))

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{
			"id":          u.Id,
			"username":    u.Username,
			"first_name":  u.FirstName,
			"last_name":   u.LastName,
			"nickname":    u.Nickname,
			"email":       u.Email,
			"position":    u.Position,
			"roles":       u.Roles,
			"is_bot":      u.IsBot,
			"create_time": formatMilli(u.CreateAt),
		},
	)
}
