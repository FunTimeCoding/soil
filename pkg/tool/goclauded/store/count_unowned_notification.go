package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/notification"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) CountUnownedNotification(x context.Context) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(notification.Stub()).Where(
		"consumed = ? AND callsign NOT IN (?)",
		false,
		s.database.WithContext(x).Model(session.Stub()).Select(
			constant.Callsign,
		).Where(
			"callsign IS NOT NULL AND callsign != ''",
		),
	).Count(&result).Error
}
