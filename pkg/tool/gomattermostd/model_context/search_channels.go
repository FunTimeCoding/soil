package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	mattermostResponse "github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mattermost/mattermost/server/public/model"
	"strings"
)

func (s *Server) SearchChannels(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SearchChannels,
) (*mcp.CallToolResult, error) {
	if a.Query == "" {
		return response.Fail("query is required")
	}

	me, e := s.service.Me(x)

	if e != nil {
		return s.answer(x, e)
	}

	channels, e := s.service.SearchChannels(x, a.Query)

	if e != nil {
		return s.answer(x, e)
	}

	var rows []*mattermostResponse.ChannelMatch

	for _, c := range channels {
		typeName := channelTypeName(c.Type)
		displayName := c.DisplayName

		if c.Type == model.ChannelTypeDirect && displayName == "" {
			parts := strings.SplitSeq(c.Name, "__")

			for p := range parts {
				if p != me.Id {
					other, f := s.service.User(
						x,
						user_query.New().Identifier(p),
					)

					if f == nil && other != nil {
						displayName = other.Username
					}

					break
				}
			}
		}

		r := mattermostResponse.NewChannelMatch(
			c.Id,
			c.Name,
			displayName,
			typeName,
		)

		if c.LastPostAt > 0 {
			r.LastPostTime = formatMilli(c.LastPostAt)
		}

		rows = append(rows, r)
	}

	return response.SuccessAny(rows)
}
