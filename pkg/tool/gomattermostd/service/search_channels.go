package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) SearchChannels(
	x context.Context,
	query string,
) ([]*model.Channel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*model.Channel, error) {
			t, e := s.mattermost.DefaultTeam(y)

			if e != nil {
				return nil, e
			}

			return s.mattermost.SearchChannels(y, t, query)
		},
	)
}
