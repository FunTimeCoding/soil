package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) UserByName(
	x context.Context,
	name string,
) (*model.User, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*model.User, error) {
			return s.mattermost.UserByName(y, name)
		},
	)
}
