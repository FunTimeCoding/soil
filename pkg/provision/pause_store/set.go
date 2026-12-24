package pause_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"gorm.io/gorm"
)

func (s *Store) Set(
	x context.Context,
	p *pause.Pause,
) error {
	return s.mapper.WithContext(x).Transaction(
		func(t *gorm.DB) error {
			if e := t.Table(s.tableName).
				Where("1 = 1").
				Delete(pause.Stub()).Error; e != nil {
				return e
			}

			return t.Table(s.tableName).Create(p).Error
		},
	)
}
