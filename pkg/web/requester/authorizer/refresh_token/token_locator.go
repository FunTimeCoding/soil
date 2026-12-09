package refresh_token

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
)

func (a *Authorizer) tokenLocator() (string, error) {
	if a.locator != "" {
		return a.locator, nil
	}

	p, e := oidc.NewProvider(
		oidc.ClientContext(context.Background(), a.pool.Client()),
		a.issuer,
	)

	if e != nil {
		return "", e
	}

	a.locator = p.Endpoint().TokenURL

	return a.locator, nil
}
