package mock_token_store

import "context"

func (s *Store) DeleteToken(_ context.Context) (bool, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.Failure != nil {
		return false, s.Failure
	}

	found := s.token != nil
	s.token = nil

	return found, nil
}
