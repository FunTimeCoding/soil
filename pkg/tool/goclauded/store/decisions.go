package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"gorm.io/gorm"
)

func (s *Store) Decisions(x context.Context, session string) ([]*decision.Decision, error) {
	var result []*decision.Decision

	return result, relational.ReadSnapshot(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			return t.Preload(
				"Choices",
				func(d *gorm.DB) *gorm.DB { return d.Order("position") },
			).Preload(
				"Frames",
			).Preload(
				"Turns",
				func(d *gorm.DB) *gorm.DB {
					return d.Order(constant.IdentifierColumn)
				},
			).Where(
				"session = ?",
				session,
			).Order(constant.IdentifierColumn).Find(&result).Error
		},
	)
}
