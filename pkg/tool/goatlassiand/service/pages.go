package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Pages(
	x context.Context,
	space string,
	status string,
) ([]*page.Page, error) {
	return peer.Guarded(
		x,
		s.confluenceGuard,
		func(y context.Context) ([]*page.Page, error) {
			return s.confluence.SpacePages(y, space, status)
		},
	)
}
