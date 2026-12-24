package store

import "context"

func (s *Store) RemoveTags(
	x context.Context,
	identifier int64,
	tags []string,
) error {
	for _, tag := range tags {
		_, e := s.database.ExecContext(
			x,
			`DELETE FROM memory_tag WHERE memory_identifier = ? AND tag = ?`,
			identifier,
			tag,
		)

		if e != nil {
			return e
		}
	}

	return nil
}
