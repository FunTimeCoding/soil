package access_token

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/web/authorization/profile_claims"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"golang.org/x/oauth2"
	"time"
)

func (v *Verifier) UserDetail(
	x context.Context,
	token string,
) (*signed_user.User, error) {
	if _, e := v.ensureVerifier(x); e != nil {
		return nil, e
	}

	i, e := v.provider.UserInfo(
		oidc.ClientContext(x, v.pool.ExchangeClient()),
		oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}),
	)

	if e != nil {
		return nil, e
	}

	var claims profile_claims.Claims

	if f := i.Claims(&claims); f != nil {
		return nil, f
	}

	return signed_user.New(
		i.Subject,
		claims.Name,
		claims.PreferredUsername,
		i.Email,
		time.Time{},
	), nil
}
