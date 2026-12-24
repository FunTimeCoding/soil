package store

import "context"

func (s *Store) CountPoolNames(x context.Context) (int, error) {
	names, e := s.poolNames(x)

	if e != nil {
		return 0, e
	}

	return len(names), nil
}
