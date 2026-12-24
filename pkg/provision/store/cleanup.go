package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"time"
)

func (s *Store) Cleanup(x context.Context) error {
	return s.mapper.
		WithContext(x).
		Table(s.tableName).
		Where(
			constant.ExpiredCondition,
			time.Now().Add(-constant.StoreRetentionAge),
		).
		Delete(run.Stub()).Error
}
