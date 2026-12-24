package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
)

func (s *Store) Labels(x context.Context, sessionIdentifier string) ([]label.Label, error) {
	var result []label.Label

	return result, s.database.WithContext(x).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Order(
		constant.Key,
	).Order(
		constant.Value,
	).Find(
		&result,
	).Error
}
