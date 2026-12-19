package connection_supervisor

func (s *Supervisor) Detached() bool {
	detached, _ := s.outages.Detached(s.name)

	return detached
}
