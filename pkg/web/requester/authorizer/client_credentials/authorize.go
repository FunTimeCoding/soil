package client_credentials

import (
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func (a *Authorizer) Authorize(r *http.Request) error {
	s, e := a.ensureSource()

	if e != nil {
		return e
	}

	t, f := s.Token()

	if f != nil {
		return f
	}

	web.Bearer(r, t.AccessToken)

	return nil
}
