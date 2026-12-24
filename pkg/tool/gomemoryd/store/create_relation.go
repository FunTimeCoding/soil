package store

import (
	"context"
	"time"
)

func (s *Store) CreateRelation(
	x context.Context,
	sourceIdentifier int64,
	targetIdentifier int64,
	relationType string,
	at time.Time,
) error {
	now := at.UTC().Format(time.RFC3339)
	_, e := s.database.ExecContext(
		x,
		`INSERT INTO memory_relation (source_identifier, target_identifier, create_time, type)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(source_identifier, target_identifier)
		DO UPDATE SET type = excluded.type WHERE excluded.type != ''`,
		sourceIdentifier,
		targetIdentifier,
		now,
		relationType,
	)

	return e
}
