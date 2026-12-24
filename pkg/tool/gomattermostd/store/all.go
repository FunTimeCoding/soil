package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
)

func (s *Store) All(x context.Context) ([]subscription.Subscription, error) {
	var result []subscription.Subscription

	return result, s.database.WithContext(x).Find(&result).Error
}
