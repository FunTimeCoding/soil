package store

import "context"

func (s *Store) updateDocumentTitle(
	x context.Context,
	identifier int,
	title string,
	now string,
) error {
	_, e := s.database.ExecContext(
		x,
		"UPDATE document SET title = ?, modify_time = ? WHERE identifier = ?",
		title,
		now,
		identifier,
	)

	return e
}
