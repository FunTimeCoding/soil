package service

func (s *Service) RestoreDependencies() error {
	v, e := s.store.Dependencies()

	if e != nil {
		return e
	}

	s.metric.SetResting(v)

	return nil
}
