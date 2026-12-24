package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"net/http"
)

func (o *Tester) RevokeOtherSessions(authenticationCookie *http.Cookie) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.server.Service().DeleteOtherAuthenticationSessions(
			o.t.Context(),
			authenticationCookie.Value,
		),
	)
}
