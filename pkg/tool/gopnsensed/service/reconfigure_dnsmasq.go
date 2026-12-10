package service

import "context"

func (s *Service) ReconfigureDnsmasq(x context.Context) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		s.client.ReconfigureDnsmasq,
	)
}
