package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"gorm.io/gorm"
)

func (s *Store) BumpDecision(x context.Context, identifier uint) error {
	return s.database.WithContext(x).Model(decision.Stub()).Where(
		"identifier = ?",
		identifier,
	).UpdateColumn("bumped", gorm.Expr("bumped + 1")).Error
}
