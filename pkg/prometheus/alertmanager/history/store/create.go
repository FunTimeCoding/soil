package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Store) Create(x context.Context, r record.Record) error {
	return s.database.WithContext(x).Create(&r).Error
}
