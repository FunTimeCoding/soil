package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreatePage(
	x context.Context,
	space string,
	parent string,
	title string,
	body string,
	draft bool,
) (*page.Page, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.confluenceGuard,
		func(y context.Context) (*page.Page, error) {
			if draft {
				return s.confluence.CreateDraftPage(
					y,
					space,
					parent,
					title,
					body,
				)
			}

			return s.confluence.CreatePage(y, space, parent, title, body)
		},
	)
}
