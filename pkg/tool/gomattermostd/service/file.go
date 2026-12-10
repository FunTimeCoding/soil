package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) File(
	x context.Context,
	identifier string,
) ([]byte, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]byte, error) {
			return s.mattermost.File(y, identifier)
		},
	)
}
