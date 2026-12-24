package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_turn"
)

func (s *Store) DecisionTurnCount(
	x context.Context,
	identifier uint,
	author constant.Author,
) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(decision_turn.Stub()).Where(
		"decision_identifier = ? AND author = ?",
		identifier,
		author,
	).Count(&result).Error
}
