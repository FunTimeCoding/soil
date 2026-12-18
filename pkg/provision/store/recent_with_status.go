package store

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"time"
)

func (s *Store) RecentWithStatus(
	limit int,
	status string,
) ([]run.Run, error) {
	var result []run.Run

	return result, s.mapper.
		Table(s.tableName).
		Where("created_at > ?", time.Now().Add(-constant.StoreRetentionAge)).
		Where("status = ?", status).
		Order("created_at desc").
		Limit(limit).
		Find(&result).Error
}
