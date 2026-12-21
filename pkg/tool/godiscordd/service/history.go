package service

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/peer"
	"time"
)

func (s *Service) History(
	x context.Context,
	channel snowflake.ID,
	since time.Time,
	limit int,
) ([]*message.Message, int, error) {
	if since.IsZero() {
		result, e := peer.Guarded(
			x,
			s.guard,
			func(y context.Context) ([]*message.Message, error) {
				return s.discord.RecentMessages(y, channel, limit)
			},
		)

		return result, 0, e
	}

	result, e := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*message.Message, error) {
			return s.discord.Messages(y, channel, since)
		},
	)

	if e != nil {
		return nil, 0, e
	}

	truncated := max(0, len(result)-limit)

	return result[truncated:], truncated, nil
}
