package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) resolveTag(
	x context.Context,
	name string,
) (int, error) {
	t, e := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*tag.Tag, error) { return s.client.Tag(y, name) },
	)

	if e != nil {
		return 0, e
	}

	return t.Identifier, nil
}
