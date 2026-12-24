package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
)

func (s *Store) RevokeRefreshToken(
	x context.Context,
	requestIdentifier string,
) error {
	return s.database(x).Model(refresh_token.Stub()).Where(
		"request_identifier = ?",
		requestIdentifier,
	).Update("active", false).Error
}
