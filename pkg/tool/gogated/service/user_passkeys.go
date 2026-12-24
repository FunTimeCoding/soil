package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
)

func (s *Service) UserPasskeys(
	x context.Context,
	userIdentifier string,
) ([]*passkey.Passkey, error) {
	return s.store.UserPasskeys(x, userIdentifier, s.webAuthn.Config.RPID)
}
