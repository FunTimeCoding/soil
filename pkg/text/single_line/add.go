package single_line

func (l *Line) Add(s string) *Line {
	if s == "" {
		return l
	}

	l.lines = append(l.lines, s)

	return l
}
