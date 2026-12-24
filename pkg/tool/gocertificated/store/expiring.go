package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"time"
)

func (s *Store) Expiring(x context.Context, before time.Time) ([]record.Record, error) {
	var result []record.Record

	return result, s.database.WithContext(x).
		Where("not_after < ? AND revoked_at IS NULL", before).
		Order("not_after").
		Find(&result).Error
}
