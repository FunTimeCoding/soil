package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
)

func (s *Service) SetHost(
	x context.Context,
	identifier string,
	h *request.Host,
	apply bool,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			if e := s.client.SetHost(y, identifier, h); e != nil {
				return e
			}

			return s.reconfigureWhen(y, apply)
		},
	)
}
