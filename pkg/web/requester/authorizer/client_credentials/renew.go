package client_credentials

import "context"

func (a *Authorizer) Renew(x context.Context) error {
	_, e := a.current(x, true)

	return e
}
