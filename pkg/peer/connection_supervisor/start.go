package connection_supervisor

func (s *Supervisor) Start() {
	s.started.Do(func() { go s.loop() })
}
