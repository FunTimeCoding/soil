package store

import "context"

func (s *Store) DeleteRelation(
	x context.Context,
	sourceIdentifier int64,
	targetIdentifier int64,
) (bool, error) {
	result, e := s.database.ExecContext(
		x,
		`DELETE FROM memory_relation
		WHERE source_identifier = ? AND target_identifier = ?`,
		sourceIdentifier,
		targetIdentifier,
	)

	if e != nil {
		return false, e
	}

	affected, e := result.RowsAffected()

	if e != nil {
		return false, e
	}

	return affected > 0, nil
}
