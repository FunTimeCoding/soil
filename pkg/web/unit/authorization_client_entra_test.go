package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/unit/authentication_tester"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestClientSignsInAgainstEntra(t *testing.T) {
	o := authentication_tester.New(t)
	back := o.Authenticate("")
	assert.Integer(t, http.StatusFound, back.Status)
	assert.String(t, "/", back.Location)
	page := o.Page(o.UserCookie(back))
	assert.Integer(t, http.StatusOK, page.Status)
	assert.True(t, page.Body != "")
	assert.True(t, page.Body != o.Provider.User.Object)
}

func TestSignInAsksForProfileWithNonceAndChallenge(t *testing.T) {
	o := authentication_tester.New(t)
	l, e := url.Parse(o.Start("").Location)
	assert.NoError(t, e)
	assert.String(
		t,
		join.Empty(
			strings.TrimSuffix(o.Provider.Issuer(), "/v2.0"),
			"/oauth2/v2.0/authorize",
		),
		join.Empty(l.Scheme, "://", l.Host, l.Path),
	)
	q := l.Query()
	assert.String(t, "openid profile email", q.Get(constant.ScopeField))
	assert.String(t, "S256", q.Get("code_challenge_method"))
	assert.True(t, q.Get(constant.NonceParameter) != "")
	assert.True(t, q.Get("code_challenge") != "")
}

func TestClientRefusesTokenWithoutItsNonce(t *testing.T) {
	back := authentication_tester.New(t, identity_server.WithSkipNonce()).Authenticate(
		"",
	)
	assert.Integer(t, http.StatusUnauthorized, back.Status)
	assert.StringContains(t, "nonce mismatch", back.Body)
}

func TestClientReturnsToRequestedPage(t *testing.T) {
	back := authentication_tester.New(t).Authenticate("/alfa?bravo=charlie")
	assert.String(t, "/alfa?bravo=charlie", back.Location)
}

func TestClientKeepsForeignReturnOnSite(t *testing.T) {
	for _, foreign := range []string{
		"//evil.example/alfa",
		"/\\evil.example/alfa",
		"https://evil.example/alfa",
		"alfa",
	} {
		back := authentication_tester.New(t).Authenticate(foreign)
		assert.String(t, "/", back.Location)
	}
}

func TestProtectedPageSendsItsPathToSignIn(t *testing.T) {
	page := authentication_tester.New(t).Page(nil)
	assert.Integer(t, http.StatusFound, page.Status)
	assert.String(t, "/login?return=%2F", page.Location)
}

func TestCookiesStayPlainOverHttp(t *testing.T) {
	c := client.New(
		"http://issuer.example",
		"delta",
		"hotel",
		constant.LoginPath,
		"http://service.example/callback",
		client.DeriveKey("foxtrot"),
	)
	t.Cleanup(c.Close)
	assert.False(
		t,
		c.UserCookie(
			signed_user.New("golf", "", "", "", time.Now().Add(time.Hour)),
		).Secure,
	)
}

func TestCookiesSecureThroughSignIn(t *testing.T) {
	o := authentication_tester.New(t)
	assert.True(t, o.FlowCookie(o.Start("")).Secure)
	assert.True(t, o.UserCookie(o.Authenticate("")).Secure)
}

func TestCookiesSecureOverHttps(t *testing.T) {
	c := client.New(
		"https://issuer.example",
		"delta",
		"hotel",
		constant.LoginPath,
		"https://service.example/callback",
		client.DeriveKey("foxtrot"),
	)
	t.Cleanup(c.Close)
	assert.True(
		t,
		c.UserCookie(
			signed_user.New("golf", "", "", "", time.Now().Add(time.Hour)),
		).Secure,
	)
}

func TestRefusedExchangeAnswersWithProviderReason(t *testing.T) {
	o := authentication_tester.New(t, identity_server.WithCodeLifetime(0))
	back := o.Authenticate("")
	assert.Integer(t, http.StatusBadGateway, back.Status)
	assert.StringContains(t, "token exchange failed", back.Body)
	assert.StringContains(t, "AADSTS70008", back.Body)
	assert.Count(t, 1, o.Party.Reporter.Events())
}

func TestFailedDiscoveryIsRetriedNextSignIn(t *testing.T) {
	o := authentication_tester.New(t, identity_server.WithRefusedDiscovery())
	assert.Integer(t, http.StatusBadGateway, o.Start("").Status)
	assert.Integer(t, http.StatusBadGateway, o.Start("").Status)
	assert.Integer(t, 2, o.Provider.Discoveries())
}

func TestCallbackWithoutFlowStateIsRefused(t *testing.T) {
	back := authentication_tester.New(t).VisitParty(constant.CallbackPath)
	assert.Integer(t, http.StatusBadRequest, back.Status)
}

func TestSignOutClearsSubjectAndLeavesForProvider(t *testing.T) {
	o := authentication_tester.New(t)
	out := o.VisitParty(constant.LogoutPath)
	assert.Integer(t, http.StatusFound, out.Status)
	end, e := url.Parse(out.Location)
	assert.NoError(t, e)
	query := end.Query()
	end.RawQuery = ""
	assert.String(
		t,
		join.Empty(
			strings.TrimSuffix(o.Provider.Issuer(), "/v2.0"),
			"/oauth2/v2.0/logout",
		),
		end.String(),
	)
	assert.Integer(t, 36, len(query.Get(constant.ClientIdentifierParameter)))
	assert.String(
		t,
		o.Party.Address("/"),
		query.Get(constant.PostLogoutLocatorParameter),
	)
	assert.Count(t, 1, out.Cookies)
	assert.Integer(t, -1, out.Cookies[0].MaxAge)
}
