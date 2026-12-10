package mock_stream

func (s *Stream) Kill() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.killed++

	if e := s.writer.Close(); e != nil {
		return e
	}

	return s.failures.Caller()
}
