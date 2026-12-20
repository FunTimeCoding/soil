package forward_supervisor

func (s *Supervisor) Close() {
	for _, f := range s.All() {
		f.Stop()
	}

	s.running.Wait()
}
