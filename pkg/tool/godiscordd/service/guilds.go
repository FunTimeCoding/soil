package service

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Guilds(x context.Context) ([]discord.OAuth2Guild, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]discord.OAuth2Guild, error) {
			return s.discord.Guilds(y)
		},
	)
}
