package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
)

func (o *Tester) OpenLogin(
	clientIdentifier string,
	redirectLocator string,
) *http.Cookie {
	o.t.Helper()
	form := o.Exchange(
		o.authorizeRequest(
			clientIdentifier,
			redirectLocator,
			constant.ScopeOpenIdentity,
			"state-of-login",
			computeCodeChallenge(
				"verifier-of-login-at-least-43-characters-long",
			),
		),
	)
	errors.PanicClose(form.Body)
	result := findCookie(form, constant.CookieName)

	if result == nil {
		o.t.Fatal("no login session cookie returned")
	}

	return result
}
