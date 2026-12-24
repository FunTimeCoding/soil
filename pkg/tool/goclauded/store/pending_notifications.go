package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/notification"
)

func (s *Store) PendingNotifications(
	x context.Context,
	sessionIdentifier string,
) ([]notification.Notification, error) {
	var result []notification.Notification

	if e := s.database.WithContext(x).Where(
		"session_identifier = ? AND consumed = ?",
		sessionIdentifier,
		false,
	).Order(
		constant.CreateTimeColumn,
	).Find(
		&result,
	).Error; e != nil {
		return nil, e
	}

	if len(result) > 0 {
		if e := s.database.WithContext(x).Model(notification.Stub()).Where(
			"session_identifier = ? AND consumed = ?",
			sessionIdentifier,
			false,
		).Update("consumed", true).Error; e != nil {
			return nil, e
		}
	}

	return result, nil
}
