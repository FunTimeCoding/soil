package service

import "context"

func (s *Service) DeleteCable(
	x context.Context,
	identifier int64,
) error {
	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.client.DeleteCable(y, identifier)
		},
	)
}
