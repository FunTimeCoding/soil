package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
)

func (s *Store) MarkRead(session string) {
	errors.PanicOnError(
		s.mapper.Model(decision.Stub()).Where(
			"session = ? AND input_time IS NOT NULL AND read_time IS NULL",
			session,
		).Update(constant.ReadTimeColumn, s.clock()).Error,
	)
}
