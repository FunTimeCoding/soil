package token_session

import (
	"authelia.com/provider/oauth2"
	"authelia.com/provider/oauth2/handler/openid"
)

func (s *Session) Clone() oauth2.Session {
	if s == nil {
		return nil
	}

	return &Session{
		DefaultSession:        *s.DefaultSession.Clone().(*openid.DefaultSession),
		AuthenticationSession: s.AuthenticationSession,
	}
}
