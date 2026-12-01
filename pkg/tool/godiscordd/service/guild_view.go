package service

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
)

func (s *Service) GuildView(
	x context.Context,
	guild snowflake.ID,
) (*View, error) {
	guilds, e := s.Guilds(x)

	if e != nil {
		return nil, e
	}

	channels, f := s.Channels(x, guild)

	if f != nil {
		return nil, f
	}

	return &View{Guilds: guilds, Guild: guild, Channels: channels}, nil
}
