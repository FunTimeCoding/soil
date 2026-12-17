package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) ResolveChannel(
	x context.Context,
	identifier string,
	name string,
) (*model.Channel, error) {
	if name != "" {
		return s.Channel(x, channel_query.New().Name(name))
	}

	return s.Channel(x, channel_query.New().Identifier(identifier))
}
