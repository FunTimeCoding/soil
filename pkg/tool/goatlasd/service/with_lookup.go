package service

import "context"

func (s *Service) WithLookup(
	l func(context.Context, string) ([]string, error),
) *Service {
	s.lookup = l

	return s
}
