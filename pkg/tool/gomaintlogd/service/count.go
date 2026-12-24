package service

import "context"

func (s *Service) Count(x context.Context) (int, error) {
	return s.store.Count(x)
}
