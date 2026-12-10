package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/destination"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
)

func (s *Service) PostChannelMessage(
	x context.Context,
	team string,
	channel string,
	text string,
	mention []string,
) (*message.Message, error) {
	t, h, e := s.resolveChannel(x, team, channel)

	if e != nil {
		return nil, e
	}

	return s.post(x, destination.Channel(t, h), text, mention)
}
