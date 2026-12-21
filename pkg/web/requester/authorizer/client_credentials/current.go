package client_credentials

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

func (a *Authorizer) current(
	x context.Context,
	renew bool,
) (*oauth2.Token, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if !renew && a.token.Valid() {
		return a.token, nil
	}

	y := oidc.ClientContext(x, a.pool.ExchangeClient())

	if e := a.ensureConfiguration(y); e != nil {
		return nil, e
	}

	t, e := a.configuration.Token(y)

	if e != nil {
		return nil, e
	}

	a.token = t

	return t, nil
}
