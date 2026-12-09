package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
	"net/url"
)

func (o *Tester) Browse(locator string) string {
	o.t.Helper()
	form := o.Exchange(request.Absolute(locator))
	errors.PanicClose(form.Body)
	session := findCookie(form, constant.CookieName)

	if session == nil {
		o.t.Fatalf("no login session cookie for %s", locator)
	}

	signed := o.Exchange(
		o.Target("/authorize").
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					url.Values{
						constant.MailField:     {constant.FixtureMail},
						constant.PasswordField: {constant.FixturePassword},
						constant.SourceField:   {constant.SourceLocal},
					}.Encode(),
				),
			).
			WithCookie(session),
	)
	errors.PanicClose(signed.Body)
	result := signed.Header.Get("Location")

	if result == "" {
		o.t.Fatalf(
			"no callback after signing in, status: %d",
			signed.StatusCode,
		)
	}

	return result
}
