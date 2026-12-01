package flow_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/result"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/google/uuid"
	"net/http"
	"net/url"
)

func (o *Tester) Authorize(
	clientIdentifier string,
	redirectLocator string,
) *result.Authorize {
	o.t.Helper()
	verifier := fmt.Sprintf("%s%s", uuid.New(), uuid.New())
	state := uuid.New().String()
	form := o.Exchange(
		o.authorizeRequest(
			clientIdentifier,
			redirectLocator,
			"openid offline",
			state,
			computeCodeChallenge(verifier),
		),
	)
	errors.PanicClose(form.Body)
	session := findCookie(form, constant.CookieName)

	if session == nil {
		o.t.Fatal("no login session cookie returned")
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
					}.Encode(),
				),
			).
			WithCookie(session),
	)
	errors.PanicClose(signed.Body)
	location := signed.Header.Get("Location")

	if location == "" {
		o.t.Fatalf("no redirect location, status: %d", signed.StatusCode)
	}

	parsed, e := url.Parse(location)
	assert.FatalOnError(o.t, e)
	code := parsed.Query().Get(constant.ResponseCode)

	if code == "" {
		o.t.Fatalf("no code in redirect: %s", location)
	}

	assert.String(o.t, state, parsed.Query().Get("state"))

	return result.NewAuthorize(
		code,
		verifier,
		redirectLocator,
		findCookie(signed, constant.AuthenticationCookieName),
	)
}
