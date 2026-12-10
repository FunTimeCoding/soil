package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/forward"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Forwards(
	x context.Context,
	phrase string,
) ([]*forward.Forward, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*forward.Forward, error) {
			return s.client.Forwards(y, phrase)
		},
	)
}
