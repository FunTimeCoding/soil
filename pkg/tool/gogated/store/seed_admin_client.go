package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"golang.org/x/crypto/bcrypt"
)

func (s *Store) SeedAdminClient(
	x context.Context,
	identifier string,
	secret string,
	issuer string,
) error {
	seeded, e := s.ClientExists(x, identifier)

	if e != nil || seeded {
		return e
	}

	hash, f := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)

	if f != nil {
		return f
	}

	return s.database(x).Create(
		client.New(
			identifier,
			string(hash),
			join.Empty(issuer, webConstant.CallbackPath),
			join.Space(
				constant.GrantAuthorizationCode,
				constant.GrantRefreshToken,
			),
			constant.ResponseCode,
			join.Space(
				constant.ScopeOpenIdentity,
				constant.ScopeOffline,
				constant.ScopeProfile,
				constant.ScopeEmail,
			),
			false,
			constant.AuthMethodClientSecretPost,
		),
	).Error
}
