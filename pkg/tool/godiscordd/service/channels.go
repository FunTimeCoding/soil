package service

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Channels(
	x context.Context,
	guild snowflake.ID,
) ([]discord.GuildChannel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]discord.GuildChannel, error) {
			return s.discord.Channels(y, guild)
		},
	)
}
