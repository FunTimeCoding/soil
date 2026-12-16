package service

import "context"

func (s *Service) DeleteInternet(
	x context.Context,
	identifier int64,
) error {
	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.client.DeleteInternet(y, identifier)
		},
	)
}
