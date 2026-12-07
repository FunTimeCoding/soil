package token_session

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/ory/fosite/token/jwt"
)

func (s *Session) GetJWTClaims() jwt.JWTClaimsContainer {
	return &jwt.JWTClaims{
		Subject: s.Subject,
		Extra: map[string]any{
			webConstant.ClientIdentifierClaim: s.ClientIdentifier,
		},
	}
}
