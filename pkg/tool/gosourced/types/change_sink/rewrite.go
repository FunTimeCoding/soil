package change_sink

func (s *Sink) Rewrite(
	path string,
	expected []byte,
	content []byte,
) {
	if !s.encloses(path) {
		return
	}

	s.layer.GuardContent(path, expected)
	s.layer.Write(s.layer.Destination(path), content)
	s.changes++
}
