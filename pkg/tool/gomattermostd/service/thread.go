package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) Thread(
	x context.Context,
	p *model.Post,
) ([]*post.Post, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*post.Post, error) {
			return s.mattermost.Thread(y, p)
		},
	)
}
