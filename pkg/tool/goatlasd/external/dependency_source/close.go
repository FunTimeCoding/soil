package dependency_source

func (s *Source) Close() {
	s.client.Close()
}
