package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) TeamChannel(
	x context.Context,
	name string,
) (*model.Channel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*model.Channel, error) {
			return s.mattermost.TeamChannel(y, name)
		},
	)
}
