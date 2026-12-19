package keychain_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/keychain"
	"golang.org/x/oauth2"
)

func (s *Store) FindToken(x context.Context) (*oauth2.Token, bool, error) {
	refresh, found, e := keychain.Find(x, s.service, s.account)

	if e != nil || !found {
		return nil, false, e
	}

	return &oauth2.Token{RefreshToken: refresh}, true, nil
}
