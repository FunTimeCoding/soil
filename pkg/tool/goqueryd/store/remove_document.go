package store

import "context"

func (s *Store) removeDocument(
	x context.Context,
	collection string,
	path string,
) error {
	_, e := s.database.ExecContext(
		x,
		"DELETE FROM document WHERE collection = ? AND path = ?",
		collection,
		path,
	)

	return e
}
