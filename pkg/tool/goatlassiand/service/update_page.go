package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdatePage(
	x context.Context,
	identifier string,
	title string,
	markdown string,
	message string,
) (*page.Page, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.confluenceGuard,
		func(y context.Context) (*page.Page, error) {
			return s.confluence.UpdatePage(
				y,
				identifier,
				title,
				markdown,
				message,
			)
		},
	)
}
