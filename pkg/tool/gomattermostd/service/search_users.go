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
			t, e := s.mattermost.DefaultTeam(y)

			if e != nil {
				return nil, e
			}

			return s.mattermost.SearchUsers(y, t, query, limit)
		},
	)
}
