package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
)

func (s *Store) All(x context.Context) ([]subscription.Subscription, error) {
	var result []subscription.Subscription

	return result, s.database.WithContext(x).Order("identifier").Find(&result).Error
}
