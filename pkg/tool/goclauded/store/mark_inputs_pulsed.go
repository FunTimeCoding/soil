package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"time"
)

func (s *Store) MarkInputsPulsed(
	x context.Context,
	session string,
	through time.Time,
) error {
	return s.database.WithContext(x).Model(decision.Stub()).Where(
		"session = ? AND input_time IS NOT NULL AND input_time <= ? AND pulse_time IS NULL",
		session,
		through,
	).Update(constant.PulseTimeColumn, s.clock()).Error
}
