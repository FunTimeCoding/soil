package service

import "context"

func (s *Service) reindex(x context.Context, identifier int64) error {
	m, e := s.store.GetMemory(x, identifier)

	if e != nil {
		return e
	}

	s.index(x, m)

	return nil
}
