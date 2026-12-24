package store

import "context"

func (s *Store) Prune(x context.Context) (int64, error) {
	for _, statement := range []string{
		`DELETE FROM embedding
		WHERE NOT EXISTS (SELECT 1 FROM document d WHERE d.hash = embedding.hash)`,
		`DELETE FROM embedding_failure
		WHERE NOT EXISTS (
			SELECT 1 FROM document d WHERE d.hash = embedding_failure.hash
		)`,
	} {
		if _, e := s.database.ExecContext(x, statement); e != nil {
			return 0, e
		}
	}

	r, f := s.database.ExecContext(
		x,
		`DELETE FROM content
		WHERE NOT EXISTS (SELECT 1 FROM document d WHERE d.hash = content.hash)`,
	)

	if f != nil {
		return 0, f
	}

	return r.RowsAffected()
}
