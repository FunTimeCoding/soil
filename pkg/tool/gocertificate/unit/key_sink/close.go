package key_sink

func (s *Sink) Close() error {
	s.Closed = true

	return nil
}
