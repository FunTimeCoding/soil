package token_session

import "github.com/ory/fosite/token/jwt"

func New(
	authenticationSession string,
	clientIdentifier string,
	claims *jwt.IDTokenClaims,
) *Session {
	return &Session{
		Claims:                claims,
		Subject:               claims.Subject,
		AuthenticationSession: authenticationSession,
		ClientIdentifier:      clientIdentifier,
	}
}
