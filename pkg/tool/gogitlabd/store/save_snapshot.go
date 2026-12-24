package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/snapshot"
)

func (s *Store) SaveSnapshot(x context.Context, v *snapshot.Snapshot) error {
	return s.database.WithContext(x).Save(v).Error
}
