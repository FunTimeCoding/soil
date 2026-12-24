package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"time"
)

func (s *Store) Revoke(
	x context.Context,
	serial string,
	moment time.Time,
) error {
	return s.database.WithContext(x).
		Model(record.Stub()).
		Where("serial = ? AND revoked_at IS NULL", serial).
		Update("revoked_at", moment).Error
}
