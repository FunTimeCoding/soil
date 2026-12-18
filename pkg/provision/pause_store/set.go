package pause_store

import (
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"gorm.io/gorm"
)

func (s *Store) Set(p *pause.Pause) error {
	return s.mapper.Transaction(
		func(x *gorm.DB) error {
			if e := x.Table(s.tableName).
				Where("1 = 1").
				Delete(pause.Stub()).Error; e != nil {
				return e
			}

			return x.Table(s.tableName).Create(p).Error
		},
	)
}
