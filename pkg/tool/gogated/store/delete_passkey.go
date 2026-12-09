package store

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"

func (s *Store) DeletePasskey(
	userIdentifier string,
	identifier string,
) (bool, error) {
	r := s.mapper.Where(
		map[string]any{
			"identifier":      identifier,
			"user_identifier": userIdentifier,
		},
	).Delete(passkey.Stub())

	return r.RowsAffected > 0, r.Error
}
