package service

import "context"

func (s *Service) Generate(
	x context.Context,
	names []string,
) error {
	_, e := s.generateReport(x, names, nil)

	return e
}
