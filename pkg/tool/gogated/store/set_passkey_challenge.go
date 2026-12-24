package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
)

func (s *Store) SetPasskeyChallenge(
	x context.Context,
	loginSession string,
	challenge string,
) error {
	return s.database(x).Model(login_session.Stub()).
		Where("identifier = ?", loginSession).
		Update("passkey_challenge", challenge).Error
}
