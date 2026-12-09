package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/iterm/screen"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ReadScreen(
	x context.Context,
	identifier string,
) (*screen.Screen, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*screen.Screen, error) {
			return s.client.ReadScreen(y, identifier)
		},
	)
}
