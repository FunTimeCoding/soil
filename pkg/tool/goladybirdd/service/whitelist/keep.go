package whitelist

func (s *Service) Keep(raw string) error {
	d, e := domain(raw)

	if e != nil {
		return e
	}

	if f := s.store.Add(d); f != nil {
		return f
	}

	s.notifier.NotifyDebounced()

	return nil
}
