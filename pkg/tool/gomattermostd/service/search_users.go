package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) SearchUsers(
	x context.Context,
	query string,
	limit int,
) ([]*model.User, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*model.User, error) {
			return s.mattermost.SearchUsers(
				y,
				s.mattermost.DefaultTeam(),
				query,
				limit,
			)
		},
	)
}
