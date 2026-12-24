package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
	"time"
)

func (s *Store) CreateAuthenticationSession(
	x context.Context,
	userIdentifier string,
	userAgent string,
	address string,
	authenticationTime time.Time,
) (string, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	identifier := hex.EncodeToString(b)
	e := s.database(x).Create(
		authentication_session.New(
			identifier,
			userIdentifier,
			userAgent,
			address,
			authenticationTime,
		),
	).Error

	return identifier, e
}
