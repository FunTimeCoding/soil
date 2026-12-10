package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) Channel(
	x context.Context,
	identifier string,
) (*model.Channel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*model.Channel, error) {
			return s.mattermost.Channel(y, identifier)
		},
	)
}
