package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
	"gorm.io/gorm"
)

func (s *Store) Compact(x context.Context) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			var result []seed.Seed

			if e := t.Order("position").Find(&result).Error; e != nil {
				return e
			}

			for i, v := range result {
				target := i + 1

				if v.Position == target {
					continue
				}

				if f := t.Model(seed.Stub()).
					Where("identifier = ?", v.Identifier).
					Update("position", target).Error; f != nil {
					return f
				}
			}

			return nil
		},
	)
}
