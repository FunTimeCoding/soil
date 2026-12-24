package service

import "context"

func (s *Service) ListScopes(x context.Context) ([]string, error) {
	return s.store.ListScopes(x)
}
