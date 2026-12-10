package service

import "context"

func (s *Service) DeleteHost(
	x context.Context,
	identifier string,
	apply bool,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			if e := s.client.DeleteHost(y, identifier); e != nil {
				return e
			}

			return s.reconfigureWhen(y, apply)
		},
	)
}
