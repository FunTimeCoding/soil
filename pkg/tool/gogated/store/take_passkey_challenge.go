package store

import (
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
)

func (s *Store) TakePasskeyChallenge(loginSession string) (string, error) {
	var row login_session.LoginSession
	found, e := relational.FindOne(
		s.mapper.Where("identifier = ?", loginSession),
		&row,
	)

	if e != nil || !found || row.PasskeyChallenge == "" {
		return "", e
	}

	r := s.mapper.Model(login_session.Stub()).
		Where(
			"identifier = ? AND passkey_challenge = ?",
			loginSession,
			row.PasskeyChallenge,
		).
		Update("passkey_challenge", "")

	if r.Error != nil || r.RowsAffected == 0 {
		return "", r.Error
	}

	return row.PasskeyChallenge, nil
}
