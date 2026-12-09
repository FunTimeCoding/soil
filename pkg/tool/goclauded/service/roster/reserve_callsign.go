package roster

func (s *Service) ReserveCallsign(resumed string) (string, error) {
	if resumed != "" {
		return s.store.RestoreCallsign(resumed)
	}

	return s.store.ReserveCallsign()
}
