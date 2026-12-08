package index

func (s *Snapshot) Marked(
	name string,
	key string,
) bool {
	return s.store.Has(s.marksStore(name), key)
}
