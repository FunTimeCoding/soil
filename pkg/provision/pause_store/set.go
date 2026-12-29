package pause_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/relational"
	"gorm.io/gorm"
)

func (s *Store) Set(
	x context.Context,
	p *pause.Pause,
) (*pause.Pause, error) {
	var stored pause.Pause

	if e := relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(t *gorm.DB) error {
			stored = *p

			if f := t.Table(s.tableName).
				Where("1 = 1").
				Delete(pause.Stub()).Error; f != nil {
				return f
			}

			return t.Table(s.tableName).Create(&stored).Error
		},
	); e != nil {
		return nil, e
	}

	return &stored, nil
}
