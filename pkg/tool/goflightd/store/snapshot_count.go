package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
)

func (s *Store) SnapshotCount(x context.Context) (int64, error) {
	var result int64
	e := s.database.WithContext(x).Model(snapshot.Stub()).Count(&result).Error

	return result, e
}
