package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"gorm.io/gorm"
)

func (s *Store) Decision(x context.Context, identifier uint) (*decision.Decision, error) {
	result := decision.Stub()
	e := relational.ReadSnapshot(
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
			).First(result, identifier).Error
		},
	)

	if errors.Is(e, gorm.ErrRecordNotFound) {
		return nil, not_found.New(constant.DecisionKind, identifier)
	}

	if e != nil {
		return nil, e
	}

	return result, nil
}
