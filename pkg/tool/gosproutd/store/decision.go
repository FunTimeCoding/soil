package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
	"gorm.io/gorm"
)

func (s *Store) Decision(identifier uint) (*decision.Decision, error) {
	result := decision.Stub()
	e := relational.ReadSnapshot(
		s.mapper,
		func(x *gorm.DB) error {
			return x.Preload(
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

	errors.Panic(e)

	return result, nil
}
