package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
	"gorm.io/gorm"
)

func (s *Store) SetPosition(
	x context.Context,
	identifier uint,
	target int,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			var current seed.Seed
			r := t.Limit(1).Find(&current, identifier)

			if r.Error != nil {
				return r.Error
			}

			origin := current.Position

			if r.RowsAffected == 0 || target == origin {
				return nil
			}

			shift := t.Model(seed.Stub())

			if target < origin {
				shift = shift.Where(
					"position >= ? AND position < ?",
					target,
					origin,
				).Update("position", gorm.Expr("position + 1"))
			} else {
				shift = shift.Where(
					"position > ? AND position <= ?",
					origin,
					target,
				).Update("position", gorm.Expr("position - 1"))
			}

			if shift.Error != nil {
				return shift.Error
			}

			return t.Model(&current).Update("position", target).Error
		},
	)
}
