package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) Reply(
	x context.Context,
	h *model.Channel,
	m *model.Post,
	text string,
) (*model.Post, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*model.Post, error) {
			return s.mattermost.Reply(y, h, m, text)
		},
	)
}
