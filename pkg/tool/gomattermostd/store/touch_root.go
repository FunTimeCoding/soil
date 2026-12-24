package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"time"
)

func (s *Store) TouchRoot(
	x context.Context,
	root string,
	at time.Time,
) error {
	return s.database.WithContext(x).
		Model(subscription.Stub()).
		Where("root_identifier = ?", root).
		Update(constant.LastEventTimeColumn, at).Error
}
