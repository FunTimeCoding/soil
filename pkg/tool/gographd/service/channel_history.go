package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ChannelHistory(
	x context.Context,
	team string,
	channel string,
	limit int,
) ([]*message.Message, error) {
	t, h, e := s.resolveChannel(x, team, channel)

	if e != nil {
		return nil, e
	}

	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*message.Message, error) {
			return s.client.ChannelMessages(y, t, h, limit)
		},
	)
}
