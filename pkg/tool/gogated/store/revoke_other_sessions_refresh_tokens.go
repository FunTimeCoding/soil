package store

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"

func (s *Store) RevokeOtherSessionsRefreshTokens(
	authenticationSession string,
) error {
	return s.mapper.Model(refresh_token.Stub()).Where(
		"authentication_session <> ?",
		authenticationSession,
	).Update("active", false).Error
}
