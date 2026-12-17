package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	mattermostResponse "github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Server) MyThreads(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.MyThreads,
) (*mcp.CallToolResult, error) {
	limit := a.Limit

	if limit <= 0 {
		limit = 20
	}

	opts := model.GetUserThreadsOpts{PageSize: uint64(limit), Extended: true}

	if a.MaximumAge != "" {
		since, g := parseMoment(a.MaximumAge)

		if g != nil {
			return response.Fail("invalid since format: %v", g)
		}

		opts.Since = uint64(since.UnixMilli())
	}

	threads, e := s.service.UserThreads(x, opts)

	if e != nil {
		return s.answer(x, e)
	}

	var rows []*mattermostResponse.Thread

	for _, thread := range threads.Threads {
		if a.UnreadOnly && thread.UnreadReplies == 0 {
			continue
		}

		r := mattermostResponse.NewThread(
			thread.PostId,
			thread.ReplyCount,
			thread.UnreadReplies,
			thread.UnreadMentions,
			formatMilli(thread.LastReplyAt),
		)

		if thread.Post != nil {
			r.Message = thread.Post.Message

			if thread.Post.UserId != "" {
				author, f := s.service.User(
					x,
					user_query.New().Identifier(thread.Post.UserId),
				)

				if f == nil {
					r.Author = author.Username
				}
			}

			ch, f := s.service.Channel(
				x,
				channel_query.New().Identifier(thread.Post.ChannelId),
			)

			if f == nil {
				r.Channel = s.service.ChannelDisplayName(x, ch)
			}
		}

		for _, p := range thread.Participants {
			if p != nil {
				r.Participants = append(
					r.Participants,
					mattermostResponse.NewParticipant(p.Username),
				)
			}
		}

		rows = append(rows, r)
	}

	return response.SuccessAny(
		map[string]any{
			"threads":               rows,
			"total":                 threads.Total,
			"total_unread_threads":  threads.TotalUnreadThreads,
			"total_unread_mentions": threads.TotalUnreadMentions,
		},
	)
}
