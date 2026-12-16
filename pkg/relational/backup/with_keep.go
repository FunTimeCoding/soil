package backup

import "time"

func (s *Store) WithKeep(d time.Duration) *Store {
	s.keep = d

	return s
}
