package service

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"

func (s *Service) UserPasskeys(
	userIdentifier string,
) ([]*passkey.Passkey, error) {
	return s.store.UserPasskeys(userIdentifier, s.webAuthn.Config.RPID)
}
