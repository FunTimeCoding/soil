package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) UpdateFields(
	x context.Context,
	identifier string,
	updates map[string]any,
) error {
	return s.database.WithContext(x).Model(session.Stub()).
		Where("identifier = ?", identifier).
		Updates(updates).Error
}
