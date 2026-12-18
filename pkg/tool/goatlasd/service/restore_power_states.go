package service

func (s *Service) RestorePowerStates() error {
	v, e := s.store.PowerStates()

	if e != nil {
		return e
	}

	for _, p := range v {
		s.metric.SetPowerState(p.HostName, p.State)
	}

	return nil
}
