package token_session

import "authelia.com/provider/oauth2/token/jwt"

func (s *Session) GetJWTClaims() jwt.JWTClaimsContainer {
	return &jwt.JWTClaims{Subject: s.Subject}
}
