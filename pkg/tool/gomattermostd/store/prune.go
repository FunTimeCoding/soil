package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"time"
)

func (s *Store) Prune(x context.Context, cutoff time.Time) ([]subscription.Subscription, error) {
	var result []subscription.Subscription
	e := s.database.WithContext(x).
		Where("last_event_time < ?", cutoff).
		Find(&result).Error

	if e != nil {
		return nil, e
	}

	if len(result) == 0 {
		return result, nil
	}

	return result, s.database.WithContext(x).
		Where("last_event_time < ?", cutoff).
		Delete(subscription.Stub()).Error
}
