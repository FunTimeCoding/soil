package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/passkey_user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
)

func (s *Service) enrollingUser(
	x context.Context,
	userIdentifier string,
) (*passkey_user.User, error) {
	u, e := s.store.User(x, user_query.New().Identifier(userIdentifier))

	if e != nil {
		return nil, e
	}

	if u == nil {
		return nil, not_found.New(constant.UserKind, userIdentifier)
	}

	handle, f := s.store.EnsurePasskeyHandle(
		x,
		userIdentifier,
		s.webAuthn.Config.RPID,
	)

	if f != nil {
		return nil, f
	}

	rows, g := s.UserPasskeys(x, userIdentifier)

	if g != nil {
		return nil, g
	}

	return passkey_user.New(handle, u.Mail, passkey.Credentials(rows)), nil
}
