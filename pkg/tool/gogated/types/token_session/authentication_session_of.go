package token_session

import "github.com/ory/fosite"

func AuthenticationSessionOf(s fosite.Session) string {
	if t, okay := s.(*Session); okay {
		return t.AuthenticationSession
	}

	return ""
}
