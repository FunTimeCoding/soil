package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) FindPost(
	x context.Context,
	identifier string,
) (*model.Post, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*model.Post, error) {
			return s.mattermost.FindPost(y, identifier)
		},
	)
}
