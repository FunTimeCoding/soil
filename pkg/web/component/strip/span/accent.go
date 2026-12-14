package span

func (s *Span) Accent(color string) *Span {
	s.Color = color

	return s
}
