package keychain_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/keychain"
)

func (s *Store) DeleteToken(x context.Context) (bool, error) {
	return keychain.Delete(x, s.service, s.account)
}
