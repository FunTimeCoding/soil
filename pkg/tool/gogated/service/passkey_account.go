package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
)

func (s *Service) passkeyAccount(
	x context.Context,
	handle []byte,
) (*user.User, []*passkey.Passkey, error) {
	domain := s.webAuthn.Config.RPID
	identifier, e := s.store.PasskeyOwner(x, domain, handle)

	if e != nil {
		return nil, nil, e
	}

	u, f := s.store.User(x, user_query.New().Identifier(identifier))

	if f != nil {
		return nil, nil, f
	}

	if u == nil {
		return nil, nil, not_found.New(constant.UserKind, identifier)
	}

	rows, g := s.store.UserPasskeys(x, identifier, domain)

	if g != nil {
		return nil, nil, g
	}

	return u, rows, nil
}
