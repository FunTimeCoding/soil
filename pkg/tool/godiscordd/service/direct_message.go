package service

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) DirectMessage(
	x context.Context,
	user snowflake.ID,
	text string,
) (*message.Message, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(context.Context) (*message.Message, error) {
			return s.discord.DirectMessage(user, text)
		},
	)
}
