package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
)

func (s *Store) UserPasskeys(
	x context.Context,
	userIdentifier string,
	domain string,
) ([]*passkey.Passkey, error) {
	var result []*passkey.Passkey
	e := s.database(x).Where(
		map[string]any{"user_identifier": userIdentifier, "domain": domain},
	).Order(constant.CreateTimeColumn).Find(&result).Error

	return result, e
}
