package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
)

func (s *Store) DeletePasskey(
	x context.Context,
	userIdentifier string,
	identifier string,
) (bool, error) {
	r := s.database(x).Where(
		map[string]any{
			"identifier":      identifier,
			"user_identifier": userIdentifier,
		},
	).Delete(passkey.Stub())

	return r.RowsAffected > 0, r.Error
}
