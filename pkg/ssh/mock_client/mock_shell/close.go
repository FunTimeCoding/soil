package mock_shell

func (s *Shell) Close() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.Closed++
}
