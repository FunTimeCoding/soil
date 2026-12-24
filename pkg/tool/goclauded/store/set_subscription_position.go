package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/subscription"
)

func (s *Store) SetSubscriptionPosition(
	x context.Context,
	name string,
	identifier uint,
) error {
	r := s.database.WithContext(x).Model(subscription.Stub()).Where(
		"name = ?",
		name,
	).Updates(
		map[string]any{
			constant.EventIdentifierColumn: identifier,
			constant.LastSeenColumn:        s.clock(),
		},
	)

	if r.Error != nil {
		return r.Error
	}

	if r.RowsAffected == 0 {
		return not_found.New(constant.Subscription, name)
	}

	return nil
}
