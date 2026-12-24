package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
)

func (s *Store) RevokeOtherSessionsRefreshTokens(
	x context.Context,
	authenticationSession string,
) error {
	return s.database(x).Model(refresh_token.Stub()).Where(
		"authentication_session <> ?",
		authenticationSession,
	).Update("active", false).Error
}
