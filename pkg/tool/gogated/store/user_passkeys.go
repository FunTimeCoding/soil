package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
)

func (s *Store) UserPasskeys(
	userIdentifier string,
	domain string,
) ([]*passkey.Passkey, error) {
	var result []*passkey.Passkey
	e := s.mapper.Where(
		map[string]any{"user_identifier": userIdentifier, "domain": domain},
	).Order(constant.CreateTimeColumn).Find(&result).Error

	return result, e
}
