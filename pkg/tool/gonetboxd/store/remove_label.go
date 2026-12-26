package store

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Store) RemoveLabel(
	x context.Context,
	objectType string,
	objectIdentifier int64,
	key string,
) error {
	result := s.database.WithContext(x).
		Where(
			"object_type = ? AND object_identifier = ? AND key = ?",
			objectType,
			objectIdentifier,
			key,
		).
		Delete(label.Stub())

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return not_found.New(soil.LabelKey, key)
	}

	return nil
}
