package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/types/issue_query"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Issue(
	x context.Context,
	identifier string,
) (*response.Issue, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*response.Issue, error) {
			i, e := s.client.Issue(
				y,
				issue_query.New().
					Organization(s.organization).
					Identifier(identifier),
			)

			if e != nil {
				return nil, e
			}

			return i.Raw, nil
		},
	)
}
