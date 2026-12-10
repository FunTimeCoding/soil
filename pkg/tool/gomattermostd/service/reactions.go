package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) Reactions(
	x context.Context,
	p *model.Post,
) ([]*model.Reaction, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*model.Reaction, error) {
			return s.mattermost.Reactions(y, p)
		},
	)
}
