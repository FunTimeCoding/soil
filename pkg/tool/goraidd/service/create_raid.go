package service

import "context"

func (s *Service) CreateRaid(x context.Context, filenames []string) (uint, error) {
	return s.store.CreateRaid(x, filenames)
}
