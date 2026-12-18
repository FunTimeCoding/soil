package renewable_session

import "context"

func (a *Authorizer) Renew(x context.Context) error {
	return a.inner.Renew(x)
}
