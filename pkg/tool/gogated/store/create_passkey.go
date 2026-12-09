package store

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"

func (s *Store) CreatePasskey(p *passkey.Passkey) error {
	return s.mapper.Create(p).Error
}
