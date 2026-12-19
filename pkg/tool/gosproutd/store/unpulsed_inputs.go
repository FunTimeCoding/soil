package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
)

func (s *Store) UnpulsedInputs(session string) []*decision.Decision {
	var result []*decision.Decision
	errors.PanicOnError(
		s.mapper.Where(
			"session = ? AND input_time IS NOT NULL AND read_time IS NULL AND pulse_time IS NULL",
			session,
		).Order(constant.IdentifierColumn).Find(&result).Error,
	)

	return result
}
