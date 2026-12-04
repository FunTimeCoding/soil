package flow_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/result"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/google/uuid"
	"net/http"
	"net/url"
)

func (o *Tester) AuthorizeAs(
	clientIdentifier string,
	redirectLocator string,
	scope string,
	mail string,
	password string,
	source string,
) *result.Authorize {
	o.t.Helper()
	verifier := fmt.Sprintf("%s%s", uuid.New(), uuid.New())
	state := uuid.New().String()
	form := o.Exchange(
		o.authorizeRequest(
			clientIdentifier,
			redirectLocator,
			scope,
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
						constant.MailField:     {mail},
						constant.PasswordField: {password},
						constant.SourceField:   {source},
					}.Encode(),
				),
			).
			WithCookie(session),
	)
	errors.PanicClose(signed.Body)

	return result.NewAuthorize(
		o.code(signed, state),
		verifier,
		redirectLocator,
		findCookie(signed, constant.AuthenticationCookieName),
	)
}
