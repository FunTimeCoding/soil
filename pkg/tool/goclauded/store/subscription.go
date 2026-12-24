package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/subscription"
)

func (s *Store) Subscription(x context.Context, name string) (*subscription.Subscription, error) {
	var result subscription.Subscription
	e := s.database.WithContext(x).Where("name = ?", name).First(&result).Error

	if relational.NotFound(e) {
		return nil, not_found.New(constant.Subscription, name)
	}

	if e != nil {
		return nil, e
	}

	return &result, nil
}
