package connection_supervisor

func (s *Supervisor) Claim() {
	s.outages.Claim()
}
