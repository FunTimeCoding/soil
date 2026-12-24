package transcript

import "context"

func (s *Service) RefreshCached(x context.Context, identifier string) error {
	state, exists := s.cache.Get(identifier)

	if !exists {
		return nil
	}

	return s.RefreshSession(x, identifier, state)
}
