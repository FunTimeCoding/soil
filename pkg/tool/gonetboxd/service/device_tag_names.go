package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) DeviceTagNames(
	x context.Context,
	name string,
) ([]string, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]string, error) {
			return s.client.DeviceTagNames(y, name)
		},
	)
}
