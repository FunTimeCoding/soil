package sink

func (s *Sink) Write(
	path string,
	content []byte,
) {
	if s.inside(path) {
		s.layer.Write(path, content)
		s.changes++
	}
}
