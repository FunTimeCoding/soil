package token_session

import (
	"authelia.com/provider/oauth2/token/jwt"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (s *Session) GetJWTHeader() *jwt.Headers {
	return &jwt.Headers{
		Extra: map[string]any{
			webConstant.TokenTypeHeader: webConstant.AccessTokenType,
		},
	}
}
