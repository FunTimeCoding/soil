package token_session

import (
	"authelia.com/provider/oauth2/token/jwt"
	"time"
)

func New(
	authenticationSession string,
	claims *jwt.IDTokenClaims,
	requestTime time.Time,
) *Session {
	return &Session{
		Claims:                claims,
		Subject:               claims.Subject,
		RequestedAt:           requestTime.UTC(),
		AuthenticationSession: authenticationSession,
	}
}
