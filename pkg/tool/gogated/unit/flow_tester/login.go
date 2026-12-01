package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
)

func (o *Tester) Login(
	clientIdentifier string,
	redirectLocator string,
	mail string,
	password string,
	source string,
) (int, string) {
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
	session := findCookie(form, constant.CookieName)

	if session == nil {
		o.t.Fatal("no login session cookie returned")
	}

	response := o.Exchange(
		o.Target("/authorize").
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					url.Values{
						constant.MailField:     {mail},
						constant.PasswordField: {password},
						constant.SourceField:   {source},
					}.Encode(),
				),
			).
			WithCookie(session),
	)
	defer errors.PanicClose(response.Body)
	body, e := io.ReadAll(response.Body)
	assert.FatalOnError(o.t, e)

	return response.StatusCode, string(body)
}
