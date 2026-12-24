package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) SetChannelHeader(
	x context.Context,
	h *model.Channel,
	header string,
) (*model.Channel, error) {
	return peer.GuardedWrite(
		x,
		s.guard,
		func(y context.Context) (*model.Channel, error) {
			return s.mattermost.SetChannelHeader(y, h, header)
		},
	)
}
