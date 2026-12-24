package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (s *Store) UnpulsedInputs(x context.Context, session string) ([]*decision.Decision, error) {
	var result []*decision.Decision

	return result, s.database.WithContext(x).Where(
		"session = ? AND input_time IS NOT NULL AND pulse_time IS NULL",
		session,
	).Order(constant.IdentifierColumn).Find(&result).Error
}
