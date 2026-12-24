package service

import "context"

func (s *Service) ReplaceTags(
	x context.Context,
	identifier int64,
	tags []string,
) error {
	if e := s.store.ReplaceTags(x, identifier, tags); e != nil {
		return e
	}

	return s.reindex(context.WithoutCancel(x), identifier)
}
