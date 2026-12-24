package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/impression_outbox"
)

func (s *Store) DeleteImpression(x context.Context, identifier uint) error {
	return s.database.WithContext(x).Delete(
		impression_outbox.Stub(),
		identifier,
	).Error
}
