package screen

func (s *Screen) character(r rune) {
	switch {
	case r == '\r':
		s.column = 0
	case r == '\n':
		s.lineFeed()
	case r == '\b':
		s.column = max(s.column-1, 0)
	case r < ' ':
	default:
		if s.column < s.columns {
			s.cells[s.row][s.column] = r
			s.drawn[s.row] = true
		}

		s.column++
	}
}
