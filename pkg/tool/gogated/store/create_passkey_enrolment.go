package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_enrolment"
)

func (s *Store) CreatePasskeyEnrolment(
	x context.Context,
	userIdentifier string,
	challenge string,
) (string, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	identifier := hex.EncodeToString(b)
	e := s.database(x).Create(
		passkey_enrolment.New(identifier, userIdentifier, challenge),
	).Error

	return identifier, e
}
