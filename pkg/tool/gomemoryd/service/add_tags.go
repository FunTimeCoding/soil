package service

import "context"

func (s *Service) AddTags(
	x context.Context,
	identifier int64,
	tags []string,
) error {
	if e := s.store.AddTags(identifier, tags); e != nil {
		return e
	}

	return s.reindex(x, identifier)
}
