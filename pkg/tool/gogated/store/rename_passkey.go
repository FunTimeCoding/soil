package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
)

func (s *Store) RenamePasskey(
	x context.Context,
	userIdentifier string,
	identifier string,
	name string,
) (bool, error) {
	r := s.database(x).Model(passkey.Stub()).Where(
		map[string]any{
			"identifier":      identifier,
			"user_identifier": userIdentifier,
		},
	).Update("name", name)

	return r.RowsAffected > 0, r.Error
}
