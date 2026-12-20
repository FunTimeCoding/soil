package connection_supervisor

func (s *Supervisor) Close() {
	s.scope.Cancel()
	s.connection.Close()
	s.started.Do(func() { close(s.done) })
	<-s.done
}
