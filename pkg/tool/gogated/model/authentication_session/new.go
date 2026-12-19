package authentication_session

import "time"

func New(
	identifier string,
	userIdentifier string,
	userAgent string,
	address string,
	authenticationTime time.Time,
) *AuthenticationSession {
	return &AuthenticationSession{
		Identifier:         identifier,
		UserIdentifier:     userIdentifier,
		UserAgent:          userAgent,
		Address:            address,
		AuthenticationTime: authenticationTime,
		LastUseTime:        authenticationTime,
	}
}
