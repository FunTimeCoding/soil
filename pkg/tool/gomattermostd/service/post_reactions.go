package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) PostReactions(
	x context.Context,
	identifier string,
) ([]string, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]string, error) {
			p, e := s.mattermost.FindPost(y, identifier)

			if e != nil {
				return nil, e
			}

			result := []string{}

			if !p.HasReactions {
				return result, nil
			}

			reactions, f := s.mattermost.Reactions(y, p)

			if f != nil {
				return nil, f
			}

			for _, v := range reactions {
				result = append(result, v.EmojiName)
			}

			return result, nil
		},
	)
}
