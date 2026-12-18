package client_credentials

import (
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func (a *Authorizer) Authorize(r *http.Request) error {
	t, e := a.current(r.Context(), false)

	if e != nil {
		return e
	}

	web.Bearer(r, t.AccessToken)

	return nil
}
