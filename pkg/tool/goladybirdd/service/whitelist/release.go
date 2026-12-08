package whitelist

func (s *Service) Release(raw string) error {
	d, e := domain(raw)

	if e != nil {
		return e
	}

	if f := s.store.Remove(d); f != nil {
		return f
	}

	s.notifier.NotifyDebounced()

	return nil
}
