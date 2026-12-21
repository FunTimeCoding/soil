package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
	"gorm.io/gorm"
)

func (s *Store) UnreadInputs(session string) []*decision.Decision {
	var result []*decision.Decision
	errors.Panic(
		relational.ReadSnapshot(
			s.mapper,
			func(x *gorm.DB) error {
				return x.Preload("Frames").Where(
					"session = ? AND input_time IS NOT NULL AND read_time IS NULL",
					session,
				).Order(constant.IdentifierColumn).Find(&result).Error
			},
		),
	)

	return result
}
