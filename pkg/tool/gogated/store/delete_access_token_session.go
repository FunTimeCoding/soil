package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
)

func (s *Store) DeleteAccessTokenSession(
	x context.Context,
	signature string,
) error {
	return s.database(x).Where("signature = ?", signature).
		Delete(access_token.Stub()).Error
}
