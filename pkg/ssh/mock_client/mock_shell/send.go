package mock_shell

func (s *Shell) Send(b []byte) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.Sent = append(s.Sent, append([]byte(nil), b...))

	return nil
}
