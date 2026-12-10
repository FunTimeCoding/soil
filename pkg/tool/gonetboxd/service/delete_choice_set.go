package service

import "context"

func (s *Service) DeleteChoiceSet(
	x context.Context,
	name string,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteChoiceSet(y, name)
		},
	)
}
