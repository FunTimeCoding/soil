package service

import "context"

func (s *Service) DeleteClient(x context.Context, identifier string) error {
	return s.store.DeleteClient(x, identifier)
}
