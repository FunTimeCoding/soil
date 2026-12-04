package screen

func (s *Screen) Lines() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.rendered()
}
