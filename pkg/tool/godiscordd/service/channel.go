package service

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Channel(
	x context.Context,
	identifier snowflake.ID,
) (discord.Channel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (discord.Channel, error) {
			return s.discord.Channel(y, identifier)
		},
	)
}
