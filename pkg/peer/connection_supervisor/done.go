package connection_supervisor

func (s *Supervisor) Done() <-chan struct{} {
	return s.done
}
