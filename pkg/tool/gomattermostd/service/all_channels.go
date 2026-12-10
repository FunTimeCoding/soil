package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) AllChannels(
	x context.Context,
	limit int,
	offset int,
) ([]*model.ChannelWithTeamData, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*model.ChannelWithTeamData, error) {
			return s.mattermost.AllChannels(y, limit, offset)
		},
	)
}
