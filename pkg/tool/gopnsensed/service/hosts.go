package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/host"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Hosts(
	x context.Context,
	phrase string,
) ([]*host.Host, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*host.Host, error) {
			return s.client.Hosts(y, phrase)
		},
	)
}
