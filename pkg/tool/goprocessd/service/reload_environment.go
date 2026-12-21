package service

import "context"

func (s *Service) ReloadEnvironment(x context.Context) error {
	return s.supervisor.ReloadEnvironment(x)
}
