package store

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"

func (s *Store) SetPasskeyChallenge(
	loginSession string,
	challenge string,
) error {
	return s.mapper.Model(login_session.Stub()).
		Where("identifier = ?", loginSession).
		Update("passkey_challenge", challenge).Error
}
