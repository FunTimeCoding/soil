package token_session

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/ory/fosite/token/jwt"
)

func (s *Session) GetJWTHeader() *jwt.Headers {
	return &jwt.Headers{
		Extra: map[string]any{
			webConstant.TokenTypeHeader: webConstant.AccessTokenType,
		},
	}
}
