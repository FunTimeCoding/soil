package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/space"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Spaces(x context.Context) ([]*space.Space, error) {
	return peer.Guarded(x, s.confluenceGuard, s.confluence.Spaces)
}
