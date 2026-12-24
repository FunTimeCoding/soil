package service

import "context"

func (s *Service) TagMembership(x context.Context) (map[string][]int64, error) {
	return s.store.TagMembership(x)
}
