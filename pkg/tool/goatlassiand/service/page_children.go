package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) PageChildren(
	x context.Context,
	identifier string,
) ([]*page.Page, error) {
	return peer.Guarded(
		x,
		s.confluenceGuard,
		func(y context.Context) ([]*page.Page, error) {
			return s.confluence.ChildPagesByIdentifier(y, identifier)
		},
	)
}
