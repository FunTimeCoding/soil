package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) Revoked(x context.Context) ([]record.Record, error) {
	var result []record.Record

	return result, s.database.WithContext(x).
		Where("revoked_at IS NOT NULL").
		Order("revoked_at").
		Find(&result).Error
}
