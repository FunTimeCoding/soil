package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
)

func (s *Store) DeleteRefreshTokenSession(
	x context.Context,
	signature string,
) error {
	return s.database(x).Where("signature = ?", signature).
		Delete(refresh_token.Stub()).Error
}
