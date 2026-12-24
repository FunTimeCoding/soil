package service

import "context"

func (s *Service) RemoveTags(
	x context.Context,
	identifier int64,
	tags []string,
) error {
	if e := s.store.RemoveTags(x, identifier, tags); e != nil {
		return e
	}

	return s.reindex(context.WithoutCancel(x), identifier)
}
