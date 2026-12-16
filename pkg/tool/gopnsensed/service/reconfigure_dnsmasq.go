package service

import "context"

func (s *Service) ReconfigureDnsmasq(x context.Context) error {
	return s.guard.Write(x, s.client.ReconfigureDnsmasq)
}
