package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) AddHost(
	x context.Context,
	h *request.Host,
	apply bool,
) (string, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (string, error) {
			result, e := s.client.AddHost(y, h)

			if e != nil {
				return "", e
			}

			if f := s.reconfigureWhen(y, apply); f != nil {
				return "", f
			}

			return result, nil
		},
	)
}
