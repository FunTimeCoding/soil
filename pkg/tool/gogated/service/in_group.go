package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) inGroup(
	x context.Context,
	account string,
) (bool, error) {
	return peer.Guarded(
		x,
		s.directoryGuard,
		func(y context.Context) (bool, error) {
			return s.directory.InGroup(y, account)
		},
	)
}
