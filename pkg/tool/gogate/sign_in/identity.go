package sign_in

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"golang.org/x/oauth2"
	"time"
)

func (s *SignIn) identity(
	x context.Context,
	t *oauth2.Token,
) (string, time.Time, error) {
	raw, okay := t.Extra(webConstant.IdentityTokenField).(string)

	if !okay || raw == "" {
		return "", time.Time{}, unexpected.Format(
			webConstant.AuthenticationNoIdentity,
		)
	}

	p, e := s.ensureProvider(x)

	if e != nil {
		return "", time.Time{}, e
	}

	verified, e := p.Verifier(&oidc.Config{ClientID: s.client}).Verify(
		s.context(x),
		raw,
	)

	if e != nil {
		return "", time.Time{}, e
	}

	var claims map[string]any

	if f := verified.Claims(&claims); f != nil {
		return "", time.Time{}, f
	}

	name, _ := claims[webConstant.NameClaim].(string)
	since, _ := claims[webConstant.AuthenticationTimeClaim].(float64)

	return name, time.Unix(int64(since), 0), nil
}
