package service

import "context"

func (s *Service) DeleteNote(
	x context.Context,
	identifier int,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteNote(y, identifier)
		},
	)
}
