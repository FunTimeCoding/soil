package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
)

func (s *Store) Abandon(x context.Context, present []string) ([]subscription.Subscription, error) {
	query := s.database.WithContext(x)

	if len(present) > 0 {
		query = query.Where("callsign NOT IN ?", present)
	}

	var result []subscription.Subscription

	if e := query.Find(&result).Error; e != nil {
		return nil, e
	}

	for _, v := range result {
		if e := s.database.WithContext(x).Delete(
			subscription.Stub(),
			v.Identifier,
		).Error; e != nil {
			return nil, e
		}
	}

	return result, nil
}
