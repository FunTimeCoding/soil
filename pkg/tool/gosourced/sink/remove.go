package sink

func (s *Sink) Remove(path string) {
	if s.inside(path) {
		s.layer.Remove(path)
		s.changes++
	}
}
