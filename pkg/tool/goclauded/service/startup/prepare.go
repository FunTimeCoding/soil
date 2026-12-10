package startup

func (s *Service) Prepare() {
	s.transcript.Sweep()
	s.transcript.PopulateCache()
	s.transcript.BackfillSessions()
	s.transcript.CheckConsistency()
}
