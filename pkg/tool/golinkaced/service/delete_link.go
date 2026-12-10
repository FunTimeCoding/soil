package service

import "context"

func (s *Service) DeleteLink(
	x context.Context,
	identifier int,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteLink(y, identifier)
		},
	)
}
