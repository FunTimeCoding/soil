package change_sink

func (s *Sink) Write(
	path string,
	content []byte,
) {
	if s.encloses(path) {
		s.layer.Write(path, content)
		s.changes++
	}
}
