package service

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SearchUsers(
	x context.Context,
	guild snowflake.ID,
	query string,
	limit int,
) ([]discord.Member, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]discord.Member, error) {
			return s.discord.SearchUsers(y, guild, query, limit)
		},
	)
}
