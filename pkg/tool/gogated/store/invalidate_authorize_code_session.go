package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authorization_code"
)

func (s *Store) InvalidateAuthorizeCodeSession(
	x context.Context,
	code string,
) error {
	r := s.database(x).Model(authorization_code.Stub()).
		Where("signature = ? AND active = ?", code, true).
		Update("active", false)

	if r.Error != nil {
		return r.Error
	}

	if r.RowsAffected == 0 {
		return oauth2.ErrInvalidatedAuthorizeCode
	}

	return nil
}
