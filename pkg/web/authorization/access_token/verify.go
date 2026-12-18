package access_token

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func (v *Verifier) Verify(
	x context.Context,
	token string,
) (*actor.Actor, error) {
	if t := TokenType(token); t != constant.AccessTokenType {
		return nil, fmt.Errorf("token type %q is not an access token", t)
	}

	verifier, e := v.ensureVerifier(x)

	if e != nil {
		return nil, e
	}

	verified, f := verifier.Verify(x, token)

	if f != nil {
		return nil, f
	}

	var claims map[string]any

	if g := verified.Claims(&claims); g != nil {
		return nil, g
	}

	client, _ := claims[constant.ClientIdentifierClaim].(string)

	if client == verified.Subject {
		return actor.NewService(verified.Subject), nil
	}

	return actor.NewUser(verified.Subject), nil
}
