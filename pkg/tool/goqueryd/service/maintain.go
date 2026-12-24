package service

import "context"

func (s *Service) Maintain(x context.Context) (int64, error) {
	if _, e := s.IndexCollections(x, ""); e != nil {
		return 0, e
	}

	result, f := s.Prune(x)

	if f != nil {
		return 0, f
	}

	return result, s.EmbedPending(x)
}
