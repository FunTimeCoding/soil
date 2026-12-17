package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) Channel(
	x context.Context,
	q *channel_query.Query,
) (*model.Channel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*model.Channel, error) {
			return s.mattermost.Channel(y, q)
		},
	)
}
