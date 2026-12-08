package index

import "path"

func (s *Snapshot) holds(
	kind string,
	slot string,
	key string,
) bool {
	if e := s.memo[path.Join(kind, slot)]; e != nil && e.Key == key {
		return true
	}

	return s.store.Has(kind, key)
}
