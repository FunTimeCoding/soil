package screen

func (s *Screen) control(
	final byte,
	parameters []string,
) {
	switch final {
	case 'H', 'f':
		s.row = min(parameter(parameters, 0), s.rows) - 1
		s.column = min(parameter(parameters, 1), s.columns) - 1
	case 'J':
		if parameters[0] == "2" {
			s.clear()
		}
	case 'K':
		for c := s.column; c < s.columns; c++ {
			s.cells[s.row][c] = ' '
		}
	}
}
