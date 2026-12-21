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
	return peer.GuardedWrite(
		x,
		s.guard,
		func(y context.Context) (*message.Message, error) {
			m, e := s.discord.Message(y, channel, original)

			if e != nil {
				return nil, e
			}

			return s.discord.Reply(y, m, text)
		},
	)
}
