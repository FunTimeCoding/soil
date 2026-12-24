package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
	"gorm.io/gorm"
)

func (s *Store) Reorder(x context.Context, identifiers []uint) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			for i, v := range identifiers {
				if e := t.Model(seed.Stub()).
					Where("identifier = ?", v).
					Update("position", i+1).Error; e != nil {
					return e
				}
			}

			return nil
		},
	)
}
