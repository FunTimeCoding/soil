package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) MyChannels(x context.Context) ([]*model.Channel, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*model.Channel, error) {
			me, e := s.mattermost.Me(y)

			if e != nil {
				return nil, e
			}

			t, f := s.mattermost.DefaultTeam(y)

			if f != nil {
				return nil, f
			}

			return s.mattermost.Channels(y, t, me)
		},
	)
}
