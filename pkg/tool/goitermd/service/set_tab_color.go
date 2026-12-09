package service

import "context"

func (s *Service) SetTabColor(
	x context.Context,
	sessionIdentifier string,
	red int,
	green int,
	blue int,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.SetTabColor(y, sessionIdentifier, red, green, blue)
		},
	)
}
