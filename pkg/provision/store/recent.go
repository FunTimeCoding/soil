package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"time"
)

func (s *Store) Recent(
	x context.Context,
	limit int,
	status string,
) ([]run.Run, error) {
	var result []run.Run
	q := s.mapper.WithContext(x).
		Table(s.tableName).
		Where(
			constant.RetainedCondition,
			time.Now().Add(-constant.StoreRetentionAge),
		)

	if status != "" {
		q = q.Where("status = ?", status)
	}

	return result, q.
		Order(constant.NewestRunOrder).
		Limit(limit).
		Find(&result).Error
}
