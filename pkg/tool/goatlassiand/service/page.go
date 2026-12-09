package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Page(
	x context.Context,
	identifier string,
	draft bool,
) (*page.Page, error) {
	return peer.Guarded(
		x,
		s.confluenceGuard,
		func(y context.Context) (*page.Page, error) {
			if draft {
				return s.confluence.DraftPage(y, identifier)
			}

			return s.confluence.Page(y, identifier)
		},
	)
}
