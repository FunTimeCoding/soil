package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/open_identity_session"
)

func (s *Store) DeleteOpenIDConnectSession(
	x context.Context,
	authorizeCode string,
) error {
	return s.database(x).Where("signature = ?", authorizeCode).
		Delete(open_identity_session.Stub()).Error
}
