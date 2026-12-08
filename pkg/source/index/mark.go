package index

func (s *Snapshot) Mark(
	name string,
	key string,
) {
	s.store.Write(s.marksStore(name), key, true)
}
