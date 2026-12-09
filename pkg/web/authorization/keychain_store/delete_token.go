package keychain_store

import "github.com/funtimecoding/soil/pkg/system/keychain"

func (s *Store) DeleteToken() (bool, error) {
	return keychain.Delete(s.service, s.account)
}
