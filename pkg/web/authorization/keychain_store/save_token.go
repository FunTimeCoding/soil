package keychain_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/system/keychain"
	"golang.org/x/oauth2"
)

func (s *Store) SaveToken(x context.Context, t *oauth2.Token) error {
	if t.RefreshToken == "" {
		return validation.New("token carries no refresh token: %s", s.service)
	}

	return keychain.Save(x, s.service, s.account, t.RefreshToken)
}
