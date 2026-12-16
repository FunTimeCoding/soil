package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) PostThread(
	x context.Context,
	identifier string,
) ([]*post.Post, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*post.Post, error) {
			p, e := s.mattermost.FindPost(y, identifier)

			if e != nil {
				return nil, e
			}

			return s.mattermost.Thread(y, p)
		},
	)
}
