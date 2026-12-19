package connection_supervisor

func (s *Supervisor) Close() {
	s.cancel()
	s.connection.Close()
	s.started.Do(func() { close(s.done) })
	<-s.done
}
