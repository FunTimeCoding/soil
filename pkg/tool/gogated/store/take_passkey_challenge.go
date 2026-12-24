package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
)

func (s *Store) TakePasskeyChallenge(x context.Context, loginSession string) (string, error) {
	var row login_session.LoginSession
	found, e := relational.FindOne(
		s.database(x).Where("identifier = ?", loginSession),
		&row,
	)

	if e != nil || !found || row.PasskeyChallenge == "" {
		return "", e
	}

	r := s.database(x).Model(login_session.Stub()).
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
