package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) Unpublished(x context.Context) ([]record.Record, error) {
	var result []record.Record

	return result, s.database.WithContext(x).
		Where("name != ? AND published_at IS NULL AND revoked_at IS NULL", "").
		Order("not_before").
		Find(&result).Error
}
