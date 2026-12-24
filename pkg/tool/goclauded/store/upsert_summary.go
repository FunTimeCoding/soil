package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/summary"
)

func (s *Store) UpsertSummary(
	x context.Context,
	sessionIdentifier string,
	name string,
	body string,
) error {
	var existing summary.Summary
	result := s.database.WithContext(x).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Limit(
		1,
	).Find(
		&existing,
	)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected > 0 {
		return s.database.WithContext(x).Model(&existing).Updates(
			map[string]any{"name": name, "body": body},
		).Error
	}

	return s.database.WithContext(x).Create(
		summary.New(sessionIdentifier, name, body),
	).Error
}
