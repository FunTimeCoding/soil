package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Store) Labels(
	x context.Context,
	objectType string,
	objectIdentifier int64,
) ([]*label.Label, error) {
	var result []*label.Label

	return result, s.database.WithContext(x).
		Where(
			"object_type = ? AND object_identifier = ?",
			objectType,
			objectIdentifier,
		).
		Order(constant.KeyColumn).
		Find(&result).Error
}
