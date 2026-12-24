package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
)

func (s *Store) Delete(
	x context.Context,
	callsign string,
	root string,
) (int, error) {
	r := s.database.WithContext(x).
		Where("callsign = ? AND root_identifier = ?", callsign, root).
		Delete(subscription.Stub())

	return int(r.RowsAffected), r.Error
}
