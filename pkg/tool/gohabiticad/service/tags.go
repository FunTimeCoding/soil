package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/tag"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Tags(x context.Context) ([]*tag.Tag, error) {
	return peer.Guarded(x, s.guard, s.client.Tags)
}
