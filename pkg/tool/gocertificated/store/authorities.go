package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) Authorities(x context.Context) ([]record.Record, error) {
	var result []record.Record

	return result, s.database.WithContext(x).
		Where("name != ? AND revoked_at IS NULL", "").
		Order("not_before").
		Find(&result).Error
}
