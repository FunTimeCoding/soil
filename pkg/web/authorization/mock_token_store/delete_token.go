package mock_token_store

func (s *Store) DeleteToken() (bool, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.Failure != nil {
		return false, s.Failure
	}

	found := s.token != nil
	s.token = nil

	return found, nil
}
