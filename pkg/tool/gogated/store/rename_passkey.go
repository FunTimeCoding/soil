package store

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"

func (s *Store) RenamePasskey(
	userIdentifier string,
	identifier string,
	name string,
) (bool, error) {
	r := s.mapper.Model(passkey.Stub()).Where(
		map[string]any{
			"identifier":      identifier,
			"user_identifier": userIdentifier,
		},
	).Update("name", name)

	return r.RowsAffected > 0, r.Error
}
