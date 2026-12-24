package store

import "context"

func (s *Store) MemoryNamed(
	x context.Context,
	scope string,
	name string,
) (bool, error) {
	var count int
	e := s.database.QueryRowContext(
		x,
		`SELECT COUNT(*) FROM memory WHERE scope = ? AND name = ? AND is_active = 1`,
		scope,
		name,
	).Scan(&count)

	return count > 0, e
}
