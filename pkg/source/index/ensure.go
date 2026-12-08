package index

func (s *Snapshot) ensure() {
	if s.fingerprints == nil {
		s.refresh()
	}
}
