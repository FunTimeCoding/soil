package load_source

func (s *Source) Parsed(path string) ([]byte, bool) {
	s.lock.Lock()
	defer s.lock.Unlock()
	content, found := s.parsed[path]

	return content, found
}
