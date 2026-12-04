package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
	"net/url"
)

func (o *Tester) walk(start *request.Request) *http.Cookie {
	o.t.Helper()
	begun := o.Exchange(start)
	errors.PanicClose(begun.Body)
	assert.Integer(o.t, http.StatusFound, begun.StatusCode)
	flow := findCookie(begun, webConstant.AuthorizationFlowCookie)
	form := o.Exchange(request.Absolute(begun.Header.Get("Location")))
	errors.PanicClose(form.Body)
	assert.Integer(o.t, http.StatusOK, form.StatusCode)
	login := findCookie(form, constant.CookieName)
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
			WithCookie(login),
	)
	errors.PanicClose(signed.Body)
	assert.Integer(o.t, http.StatusSeeOther, signed.StatusCode)
	back := o.Exchange(
		request.Absolute(signed.Header.Get("Location")).WithCookie(flow),
	)
	errors.PanicClose(back.Body)
	assert.Integer(o.t, http.StatusFound, back.StatusCode)
	result := findCookie(back, webConstant.AuthorizationUserCookie)

	if result == nil {
		o.t.Fatal("no user cookie after the callback")
	}

	return result
}
