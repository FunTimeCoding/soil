package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/alias"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Aliases(
	x context.Context,
	phrase string,
) ([]*alias.Alias, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*alias.Alias, error) {
			return s.client.Aliases(y, phrase)
		},
	)
}
