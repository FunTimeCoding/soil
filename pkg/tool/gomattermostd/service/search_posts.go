package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SearchPosts(
	x context.Context,
	terms string,
) ([]*post.Post, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*post.Post, error) {
			t, e := s.mattermost.DefaultTeam(y)

			if e != nil {
				return nil, e
			}

			list, e := s.mattermost.SearchPosts(y, t, terms)

			if e != nil {
				return nil, e
			}

			result := post.NewSlice(post.FromList(list, true))

			if f := s.mattermost.Enrich(y, result); f != nil {
				return nil, f
			}

			return result, nil
		},
	)
}
