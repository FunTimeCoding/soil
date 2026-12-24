package store

import "context"

func (s *Store) ReplaceTags(
	x context.Context,
	identifier int64,
	tags []string,
) error {
	t, e := s.database.BeginTx(x, nil)

	if e != nil {
		return e
	}

	defer rollback(t)
	_, e = t.ExecContext(
		x,
		`DELETE FROM memory_tag WHERE memory_identifier = ?`,
		identifier,
	)

	if e != nil {
		return e
	}

	for _, tag := range tags {
		_, e = t.ExecContext(
			x,
			`INSERT INTO memory_tag (memory_identifier, tag) VALUES (?, ?)`,
			identifier,
			tag,
		)

		if e != nil {
			return e
		}
	}

	return t.Commit()
}
