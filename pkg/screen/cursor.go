package screen

func (s *Screen) Cursor() (int, int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.row, s.column
}
