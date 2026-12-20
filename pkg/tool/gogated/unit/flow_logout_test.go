package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
	"testing"
)

func TestDiscoveryAdvertisesEndSession(t *testing.T) {
	o := flow_tester.New(t)
	d := o.Discovery()

	if d.EndSessionEndpoint == "" {
		t.Fatal("expected end_session_endpoint in discovery")
	}
}

func TestLogoutRevokesSessionAcrossRelyingParties(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	o.Logout(first.AuthenticationCookie)
	response := o.ResumeAuthorize(
		r.ClientIdentifier,
		"https://localhost/callback",
		first.AuthenticationCookie,
		nil,
	)
	errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusOK, response.StatusCode)
	assert.String(t, "", response.Header.Get("Location"))
}

func TestLogoutReturnsToRegisteredOrigin(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	response := o.Exchange(
		o.Target(constant.EndSessionPath).
			WithMethod(http.MethodPost).
			WithCookie(first.AuthenticationCookie).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					flow_tester.LogoutForm(
						r.ClientIdentifier,
						"https://localhost/",
					).
						Encode(),
				),
			),
	)
	errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusSeeOther, response.StatusCode)
	assert.String(t, "https://localhost/", response.Header.Get("Location"))
}

func TestLogoutToForeignOriginStaysSignedOutWithoutButton(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	response := o.Exchange(
		o.Target(constant.EndSessionPath).
			WithMethod(http.MethodPost).
			WithCookie(first.AuthenticationCookie).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					flow_tester.LogoutForm(
						r.ClientIdentifier,
						"http://elsewhere.example/",
					).
						Encode(),
				),
			),
	)
	defer errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusOK, response.StatusCode)
	page, e := io.ReadAll(response.Body)
	assert.FatalOnError(t, e)
	assert.StringContains(t, "You are signed out.", string(page))
	assert.StringNotContains(t, `type="submit"`, string(page))
}

func TestLogoutFormCarriesReturn(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	response := o.Exchange(
		o.Target(constant.EndSessionPath).
			WithCookie(first.AuthenticationCookie).
			WithParameter(
				webConstant.ClientIdentifierParameter,
				r.ClientIdentifier,
			).
			WithParameter(
				webConstant.PostLogoutLocatorParameter,
				"https://localhost/",
			),
	)
	defer errors.PanicClose(response.Body)
	page, e := io.ReadAll(response.Body)
	assert.FatalOnError(t, e)
	assert.StringContains(
		t,
		`<input type="hidden" name="post_logout_redirect_uri" value="https://localhost/">`,
		string(page),
	)
	assert.StringContains(t, r.ClientIdentifier, string(page))
}

func TestSignedOutLogoutReturnsAtOnce(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	response := o.Exchange(
		o.Target(constant.EndSessionPath).
			WithParameter(
				webConstant.ClientIdentifierParameter,
				r.ClientIdentifier,
			).
			WithParameter(
				webConstant.PostLogoutLocatorParameter,
				"https://localhost/",
			),
	)
	errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusFound, response.StatusCode)
	assert.String(t, "https://localhost/", response.Header.Get("Location"))
}

func TestLogoutGetDoesNotRevoke(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	confirm := o.Exchange(
		o.Target(constant.EndSessionPath).WithCookie(first.AuthenticationCookie),
	)
	errors.PanicClose(confirm.Body)
	assert.Integer(t, http.StatusOK, confirm.StatusCode)
	response := o.ResumeAuthorize(
		r.ClientIdentifier,
		"https://localhost/callback",
		first.AuthenticationCookie,
		nil,
	)
	errors.PanicClose(response.Body)
	location := response.Header.Get("Location")

	if location == "" {
		t.Fatal("session should survive the confirmation page")
	}

	redirect, e := url.Parse(location)
	assert.FatalOnError(t, e)

	if redirect.Query().Get(constant.ResponseCode) == "" {
		t.Fatalf("expected code in redirect: %s", location)
	}
}
