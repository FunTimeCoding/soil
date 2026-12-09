package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/search_result"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SearchPages(
	x context.Context,
	query string,
) ([]*search_result.Result, error) {
	return peer.Guarded(
		x,
		s.confluenceGuard,
		func(y context.Context) ([]*search_result.Result, error) {
			return s.confluence.Search(y, query)
		},
	)
}
