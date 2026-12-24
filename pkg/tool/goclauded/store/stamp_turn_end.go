package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"time"
)

func (s *Store) StampTurnEnd(
	x context.Context,
	sessionIdentifier string,
	at time.Time,
) error {
	return s.database.WithContext(x).Model(session.Stub()).Where(
		"identifier = ?",
		sessionIdentifier,
	).Update(constant.LastTurnEndTimeColumn, at).Error
}
