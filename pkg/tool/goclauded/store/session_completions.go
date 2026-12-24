package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Store) SessionCompletions(
	x context.Context,
	sessionIdentifier string,
) ([]completion.Completion, error) {
	var result []completion.Completion

	return result, s.database.WithContext(x).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Order(
		"create_time ASC",
	).Find(
		&result,
	).Error
}
