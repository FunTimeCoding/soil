package mock_shell

func (s *Shell) Output(b []byte) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	_, e := s.output.Write(b)

	return e
}
