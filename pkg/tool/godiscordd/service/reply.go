package service

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Reply(
	x context.Context,
	channel snowflake.ID,
	original snowflake.ID,
	text string,
) (*message.Message, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(context.Context) (*message.Message, error) {
			m, e := s.discord.Message(channel, original)

			if e != nil {
				return nil, e
			}

			return s.discord.Reply(m, text)
		},
	)
}
