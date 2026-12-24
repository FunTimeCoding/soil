package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
)

func (s *Store) CreateLoginSession(x context.Context, authorizeRequest string) (string, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	identifier := hex.EncodeToString(b)
	e := s.database(x).Create(login_session.New(identifier, authorizeRequest)).Error

	return identifier, e
}
