package screen

func (s *Screen) drawnRows() int {
	result := 0

	for _, d := range s.drawn {
		if d {
			result++
		}
	}

	return result
}
