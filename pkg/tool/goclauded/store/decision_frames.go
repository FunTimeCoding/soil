package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_frame"
)

func (s *Store) DecisionFrames(x context.Context, session string) ([]*decision_frame.Frame, error) {
	var result []*decision_frame.Frame

	return result, s.database.WithContext(x).Where(
		"session = ?",
		session,
	).Order(constant.IdentifierColumn).Find(&result).Error
}
