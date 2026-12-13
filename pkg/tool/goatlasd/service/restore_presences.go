package service

func (s *Service) RestorePresences() error {
	v, e := s.store.Presences()

	if e != nil {
		return e
	}

	for _, p := range v {
		s.metric.SetPresence(p.PlaceName, p.State)
	}

	return nil
}
