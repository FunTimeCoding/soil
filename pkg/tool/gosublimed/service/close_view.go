package service

import "context"

func (s *Service) CloseView(
	x context.Context,
	identifier int,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.CloseView(y, identifier)
		},
	)
}
