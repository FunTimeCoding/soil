package screen

func (s *Screen) lineFeed() {
	if s.row < s.rows-1 {
		s.row++

		return
	}

	copy(s.cells, s.cells[1:])
	s.cells[s.rows-1] = blank(s.columns)
	copy(s.drawn, s.drawn[1:])
	s.drawn[s.rows-1] = false
}
