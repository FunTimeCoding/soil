package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
)

func (s *Store) Create(x context.Context, v *subscription.Subscription) error {
	return s.database.WithContext(x).Create(v).Error
}
