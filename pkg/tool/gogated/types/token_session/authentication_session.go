package token_session

import "github.com/ory/fosite"

func AuthenticationSession(s fosite.Session) string {
	if t, okay := s.(*Session); okay {
		return t.AuthenticationSession
	}

	return ""
}
