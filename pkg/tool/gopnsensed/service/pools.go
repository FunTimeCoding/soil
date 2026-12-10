package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/pool"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Pools(
	x context.Context,
	phrase string,
) ([]*pool.Pool, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*pool.Pool, error) {
			return s.client.Pools(y, phrase)
		},
	)
}
