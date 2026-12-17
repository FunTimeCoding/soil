package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	mattermostResponse "github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SearchMessages(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SearchMessages,
) (*mcp.CallToolResult, error) {
	if a.Terms == "" {
		return response.Fail("terms is required")
	}

	posts, e := s.service.SearchPosts(x, a.Terms)

	if e != nil {
		return s.answer(x, e)
	}

	var rows []*mattermostResponse.MessageMatch

	for _, p := range posts {
		r := mattermostResponse.NewMessageMatch(
			p.Raw.Id,
			p.Message,
			formatTime(p.Create),
		)

		if p.User != nil {
			r.Username = p.User.Username
		}

		if p.Raw.ChannelId != "" {
			ch, f := s.service.Channel(
				x,
				channel_query.New().Identifier(p.Raw.ChannelId),
			)

			if f == nil {
				r.Channel = s.service.ChannelDisplayName(x, ch)
			}
		}

		if len(p.Raw.FileIds) > 0 {
			r.FileIds = p.Raw.FileIds
		}

		rows = append(rows, r)
	}

	return response.SuccessAny(
		map[string]any{"results": rows, "count": len(rows)},
	)
}
