package renewable_session

import "net/http"

func (a *Authorizer) Authorize(r *http.Request) error {
	return a.session.Authorize(r)
}
