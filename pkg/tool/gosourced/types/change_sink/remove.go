package change_sink

func (s *Sink) Remove(path string) {
	if s.encloses(path) {
		s.layer.Remove(path)
		s.changes++
	}
}
