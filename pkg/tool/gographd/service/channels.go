package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/channel"
)

func (s *Service) Channels(
	x context.Context,
	team string,
) ([]*channel.Channel, error) {
	identifier, e := s.resolveTeam(x, team)

	if e != nil {
		return nil, e
	}

	return s.teamChannels(x, identifier)
}
