package renewing_authorizer

import "context"

func (a *Authorizer) Renew(_ context.Context) error {
	a.Token = "fresh"
	a.Renewed++

	return nil
}
