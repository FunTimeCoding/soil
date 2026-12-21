package service

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SearchMessages(
	x context.Context,
	guild snowflake.ID,
	query string,
	limit int,
) ([]*message.Message, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*message.Message, error) {
			return s.discord.SearchMessages(y, guild, query, limit)
		},
	)
}
