package store

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"time"
)

func (s *Store) Recent(
	limit int,
	status string,
) ([]run.Run, error) {
	var result []run.Run
	q := s.mapper.
		Table(s.tableName).
		Where("created_at > ?", time.Now().Add(-constant.StoreRetentionAge))

	if status != "" {
		q = q.Where("status = ?", status)
	}

	return result, q.
		Order("created_at desc").
		Limit(limit).
		Find(&result).Error
}
