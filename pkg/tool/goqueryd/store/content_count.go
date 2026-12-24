package store

import "context"

func (s *Store) ContentCount(x context.Context) (int, error) {
	var count int

	return count, s.database.QueryRowContext(x, "SELECT COUNT(*) FROM content").Scan(
		&count,
	)
}
