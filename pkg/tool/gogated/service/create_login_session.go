package service

import "context"

func (s *Service) CreateLoginSession(x context.Context, authorizeRequest string) (string, error) {
	return s.store.CreateLoginSession(x, authorizeRequest)
}
