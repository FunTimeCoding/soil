package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
	"gorm.io/gorm"
	"time"
)

func (s *Store) UpsertSeed(
	x context.Context,
	name string,
	path string,
	contentHash string,
	content string,
	modifyTime time.Time,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			var existing seed.Seed
			found, e := relational.FindOne(t.Where("path = ?", path), &existing)

			if e != nil {
				return e
			}

			if !found {
				var maxPosition int

				if f := t.Model(seed.Stub()).
					Select("COALESCE(MAX(position), 0)").
					Scan(&maxPosition).Error; f != nil {
					return f
				}

				return t.Create(
					seed.New(
						name,
						path,
						contentHash,
						content,
						maxPosition+1,
						modifyTime,
					),
				).Error
			}

			if existing.ContentHash == contentHash &&
				existing.ModifyTime.Equal(modifyTime) {
				return nil
			}

			return t.Model(&existing).Updates(
				map[string]any{
					"name":         name,
					"content_hash": contentHash,
					"content":      content,
					"modify_time":  modifyTime,
				},
			).Error
		},
	)
}
