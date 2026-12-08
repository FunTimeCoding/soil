package index

func (s *Snapshot) UnitFiles() map[string]bool {
	result := make(map[string]bool)

	for _, u := range s.graph.Units {
		for _, f := range u.Files {
			result[f] = true
		}
	}

	return result
}
