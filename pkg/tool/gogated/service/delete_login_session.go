package service

import "context"

func (s *Service) DeleteLoginSession(x context.Context, identifier string) error {
	return s.store.DeleteLoginSession(x, identifier)
}
