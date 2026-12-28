package index

func (s *Snapshot) Covers(path string) bool {
	if _, okay := s.graph.Nodes[path]; okay {
		return true
	}

	_, okay := s.graph.Units[path]

	return okay
}
