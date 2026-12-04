package identity_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"net/http"
	"net/url"
)

func (o *Tester) Code(
	r *identity_server.Registration,
	scope string,
	nonce string,
	verifier string,
) string {
	o.t.Helper()
	status, location := o.Authorize(
		r.Identifier,
		r.Redirect,
		scope,
		nonce,
		verifier,
	)
	assert.Integer(o.t, http.StatusFound, status)
	u, e := url.Parse(location)
	assert.FatalOnError(o.t, e)
	assert.String(o.t, "state-alfa", u.Query().Get("state"))

	return u.Query().Get("code")
}
