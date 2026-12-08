package sink

func (s *Sink) Empty() bool {
	return s.changes == 0
}
