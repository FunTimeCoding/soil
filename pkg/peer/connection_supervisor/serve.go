package connection_supervisor

func (s *Supervisor) serve() error {
	s.mutex.Lock()
	s.serving = true
	s.mutex.Unlock()
	defer func() {
		s.mutex.Lock()
		s.serving = false
		s.mutex.Unlock()
	}()

	return s.connection.Serve(s.context)
}
