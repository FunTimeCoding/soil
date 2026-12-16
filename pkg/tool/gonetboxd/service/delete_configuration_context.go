package service

import "context"

func (s *Service) DeleteConfigurationContext(
	x context.Context,
	name string,
) error {
	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.client.DeleteConfigurationContext(y, name)
		},
	)
}
