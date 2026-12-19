package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"time"
)

func (s *Store) StampTurnEnd(
	sessionIdentifier string,
	at time.Time,
) error {
	return s.database.Model(session.Stub()).Where(
		"identifier = ?",
		sessionIdentifier,
	).Update(constant.LastTurnEndTimeColumn, at).Error
}
