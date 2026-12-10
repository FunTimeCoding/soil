package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/channel"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) teamChannels(
	x context.Context,
	team string,
) ([]*channel.Channel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*channel.Channel, error) {
			return s.client.Channels(y, team)
		},
	)
}
