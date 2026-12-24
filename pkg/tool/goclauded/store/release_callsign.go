package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) ReleaseCallsign(x context.Context, c string) error {
	return s.database.WithContext(x).Model(session.Stub()).Where(
		"callsign = ?",
		c,
	).Update(
		constant.Callsign,
		nil,
	).Error
}
