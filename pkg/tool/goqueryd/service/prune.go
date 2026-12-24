package service

import "context"

func (s *Service) Prune(x context.Context) (int64, error) {
	return s.store.Prune(x)
}
