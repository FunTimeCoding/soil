package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	mattermostResponse "github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) GetChannelHistory(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.GetChannelHistory,
) (*mcp.CallToolResult, error) {
	if a.ChannelIdentifier == "" && a.ChannelName == "" {
		return response.Fail("channel_id or channel_name is required")
	}

	limit := a.Limit

	if limit <= 0 {
		limit = 30
	}

	ch, e := s.service.ResolveChannel(x, a.ChannelIdentifier, a.ChannelName)

	if e != nil {
		return s.answer(x, e)
	}

	var posts []*post.Post
	var g error
	truncated := 0

	if a.MaximumAge != "" {
		since, f := parseMoment(a.MaximumAge)

		if f != nil {
			return response.Fail("invalid since format: %v", f)
		}

		posts, g = s.service.Posts(x, ch, since)

		if g != nil {
			return s.answer(x, g)
		}

		if len(posts) > limit {
			truncated = len(posts) - limit
			posts = posts[truncated:]
		}
	} else {
		posts, g = s.service.LatestPosts(x, ch, limit)

		if g != nil {
			return s.answer(x, g)
		}
	}

	rows := make([]*mattermostResponse.HistoryPost, len(posts))

	for i, p := range posts {
		r := mattermostResponse.NewHistoryPost(
			p.Raw.Id,
			p.Message,
			formatTime(p.Create),
		)

		if p.User != nil {
			r.Username = p.User.Username
		}

		if p.Raw.RootId != "" {
			r.RootIdentifier = new(p.Raw.RootId)
		}

		if len(p.Raw.FileIds) > 0 {
			r.FileIds = p.Raw.FileIds
		}

		rows[i] = r
	}

	result := map[string]any{"posts": rows, "limit": limit}

	if truncated > 0 {
		result["note"] = fmt.Sprintf(
			"showing the newest %d of %d posts since %s - narrow since or raise limit for more",
			limit,
			limit+truncated,
			a.MaximumAge,
		)
	}

	return response.SuccessAny(result)
}
