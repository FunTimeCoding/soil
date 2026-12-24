package store

import "context"

func (s *Store) SetParent(
	x context.Context,
	identifier int64,
	parentIdentifier *int64,
) error {
	_, e := s.database.ExecContext(
		x,
		`UPDATE memory SET parent_identifier = ? WHERE identifier = ?`,
		parentIdentifier,
		identifier,
	)

	return e
}
