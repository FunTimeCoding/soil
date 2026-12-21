package refresh_token

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
)

func (a *Authorizer) tokenLocator(x context.Context) (string, error) {
	if a.locator != "" {
		return a.locator, nil
	}

	p, e := oidc.NewProvider(
		oidc.ClientContext(x, a.pool.ExchangeClient()),
		a.issuer,
	)

	if e != nil {
		return "", e
	}

	a.locator = p.Endpoint().TokenURL

	return a.locator, nil
}
