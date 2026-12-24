package store

import "context"

func (s *Store) updateDocument(
	x context.Context,
	identifier int,
	title string,
	hash string,
	now string,
) error {
	_, e := s.database.ExecContext(
		x,
		"UPDATE document SET title = ?, hash = ?, modify_time = ? WHERE identifier = ?",
		title,
		hash,
		now,
		identifier,
	)

	return e
}
