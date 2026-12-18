package refresh_token

import (
	"context"
	"golang.org/x/oauth2"
)

func (a *Authorizer) current(
	x context.Context,
	renew bool,
) (*oauth2.Token, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	refused := a.token

	if !renew && usable(a.token) {
		return a.token, nil
	}

	if t := a.cached(); !renew && usable(t) {
		a.token = t

		return t, nil
	}

	unlock, e := Lock(a.directory)

	if e != nil {
		return nil, e
	}

	defer unlock()

	if t := a.cached(); usable(t) && !same(t, refused) {
		a.token = t

		return t, nil
	}

	locator, f := a.tokenLocator(x)

	if f != nil {
		return nil, f
	}

	t, f := Refresh(
		context.WithoutCancel(x),
		a.pool.Client(),
		a.issuer,
		locator,
		a.client,
		a.store,
		a.audience,
	)

	if f != nil {
		return nil, f
	}

	a.token = t

	return t, a.cache(t)
}
