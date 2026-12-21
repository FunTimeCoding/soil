package process_supervisor

func (s *Supervisor) StartProcess(name string) error {
	s.commandMutex.Lock()
	defer s.commandMutex.Unlock()
	p, e := s.process(name)

	if e != nil {
		return e
	}

	return s.spawn(p)
}
