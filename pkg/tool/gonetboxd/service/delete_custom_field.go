package service

import "context"

func (s *Service) DeleteCustomField(
	x context.Context,
	name string,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteCustomField(y, name)
		},
	)
}
