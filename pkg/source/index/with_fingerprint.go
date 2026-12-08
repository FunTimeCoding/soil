package index

func (s *Snapshot) WithFingerprint(build string) *Snapshot {
	s.build = build

	return s
}
