package service

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/passkey_user"
)

func (s *Service) enrollingUser(
	userIdentifier string,
) (*passkey_user.User, error) {
	u, e := s.store.UserByIdentifier(userIdentifier)

	if e != nil {
		return nil, e
	}

	if u == nil {
		return nil, not_found.New(constant.UserKind, userIdentifier)
	}

	handle, f := s.store.EnsurePasskeyHandle(
		userIdentifier,
		s.webAuthn.Config.RPID,
	)

	if f != nil {
		return nil, f
	}

	rows, g := s.UserPasskeys(userIdentifier)

	if g != nil {
		return nil, g
	}

	return passkey_user.New(handle, u.Mail, passkey.Credentials(rows)), nil
}
