package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (s *Store) DismissDecision(
	x context.Context,
	identifier uint,
	state constant.State,
) error {
	return s.database.WithContext(x).Model(decision.Stub()).Where(
		"identifier = ?",
		identifier,
	).Updates(
		map[string]any{"state": state, "input_time": s.clock()},
	).Error
}
