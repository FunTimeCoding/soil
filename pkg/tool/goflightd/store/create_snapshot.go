package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
)

func (s *Store) CreateSnapshot(x context.Context, v snapshot.Snapshot) error {
	return s.database.WithContext(x).Create(&v).Error
}
