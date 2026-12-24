package service

import "context"

func (s *Service) Resume(x context.Context) error {
	return s.runner.Resume(x)
}
