package service

import "context"

func (s *Service) DeleteService(
	x context.Context,
	identifier int64,
) error {
	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.client.DeleteService(y, identifier)
		},
	)
}
