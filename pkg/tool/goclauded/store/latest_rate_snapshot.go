package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/rate_snapshot"
)

func (s *Store) LatestRateSnapshot(x context.Context) (*rate_snapshot.Snapshot, error) {
	var result rate_snapshot.Snapshot
	r := s.database.WithContext(x).Order("create_time DESC").Limit(1).Find(
		&result,
	)

	if r.Error != nil {
		return nil, r.Error
	}

	if r.RowsAffected == 0 {
		return nil, nil
	}

	return &result, nil
}
