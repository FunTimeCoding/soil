package screen

func (s *Screen) clear() {
	s.cells = make([][]rune, s.rows)
	s.drawn = make([]bool, s.rows)

	for r := range s.cells {
		s.cells[r] = blank(s.columns)
	}
}
