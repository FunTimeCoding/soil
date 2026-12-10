package service

import "context"

func (s *Service) DeleteInternet(
	x context.Context,
	identifier int32,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteInternet(y, identifier)
		},
	)
}
