package token_session

import "authelia.com/provider/oauth2"

func AuthenticationSession(s oauth2.Session) string {
	if t, okay := s.(*Session); okay {
		return t.AuthenticationSession
	}

	return ""
}
