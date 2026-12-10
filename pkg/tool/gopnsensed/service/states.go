package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/state"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) States(
	x context.Context,
	phrase string,
) ([]*state.State, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*state.State, error) {
			return s.client.States(y, phrase)
		},
	)
}
