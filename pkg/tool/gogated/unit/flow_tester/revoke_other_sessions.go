package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"net/http"
)

func (o *Tester) RevokeOtherSessions(authenticationCookie *http.Cookie) {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		o.server.Service().DeleteOtherAuthenticationSessions(
			authenticationCookie.Value,
		),
	)
}
