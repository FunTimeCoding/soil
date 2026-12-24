package store

import "context"

func (s *Store) EnsurePushCollection(x context.Context, name string) error {
	_, e := s.database.ExecContext(
		x,
		`INSERT INTO collection (name, path, pattern, type)
		VALUES (?, '', '', 'push')
		ON CONFLICT(name) DO NOTHING`,
		name,
	)

	return e
}
