package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
)

func (s *Store) CreatePasskey(x context.Context, p *passkey.Passkey) error {
	return s.database(x).Create(p).Error
}
