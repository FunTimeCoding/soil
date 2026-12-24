package store

import (
	"context"
	"time"
)

func (s *Store) CreateImpression(
	x context.Context,
	content string,
	source string,
	at time.Time,
) (int64, error) {
	result, e := s.database.ExecContext(
		x,
		`INSERT INTO impression (content, source, create_time) VALUES (?, ?, ?)`,
		content,
		source,
		at.Format(time.RFC3339),
	)

	if e != nil {
		return 0, e
	}

	return result.LastInsertId()
}
