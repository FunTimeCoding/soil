package dependency

func (s *Source) Close() {
	s.client.Close()
}
