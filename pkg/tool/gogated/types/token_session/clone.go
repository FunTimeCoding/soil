package token_session

import (
	"github.com/ory/fosite"
	"github.com/ory/fosite/handler/openid"
)

func (s *Session) Clone() fosite.Session {
	if s == nil {
		return nil
	}

	return &Session{
		DefaultSession:        *s.DefaultSession.Clone().(*openid.DefaultSession),
		AuthenticationSession: s.AuthenticationSession,
		ClientIdentifier:      s.ClientIdentifier,
	}
}
