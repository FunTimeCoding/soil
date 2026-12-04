package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/unit/sign_on_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestSignInHandsUserToHook(t *testing.T) {
	o := sign_on_tester.New(t)
	back := o.SignIn("")
	page := o.Page(o.UserCookie(back))
	u := o.SignedInUser()
	assert.String(t, page.Body, u.Subject)
	assert.String(t, "Alfa Bravo", u.Name)
	assert.String(t, "alfa.bravo@example.org", u.PreferredUsername)
	assert.String(t, "alfa.bravo@example.org", u.Mail)
}

func TestUserWithoutMailSignsInWithoutMail(t *testing.T) {
	o := sign_on_tester.New(
		t,
		identity_server.WithUser(
			identity_server.User{
				Object:            "india-object",
				Name:              "India Juliett",
				PreferredUsername: "india.juliett@example.org",
			},
		),
	)
	o.SignIn("")
	u := o.SignedInUser()
	assert.String(t, "India Juliett", u.Name)
	assert.String(t, "", u.Mail)
}

func TestFailedHookRefusesSignIn(t *testing.T) {
	o := sign_on_tester.New(t)
	o.Party.FailSignIn(errors.New("name store away"))
	back := o.SignIn("")
	assert.Integer(t, http.StatusInternalServerError, back.Status)
	assert.StringContains(t, "sign-in could not be recorded", back.Body)
	assert.False(t, o.CarriesUser(back))
	assert.Count(t, 1, o.Party.Reporter.Events())
}

func TestSessionEndsWithIdentifierToken(t *testing.T) {
	o := sign_on_tester.New(t)
	before := time.Now()
	o.SignIn("")
	u := o.SignedInUser()
	assert.True(t, u.Expiry.After(before.Add(50*time.Minute)))
	assert.True(t, u.Expiry.Before(before.Add(61*time.Minute)))
}

func TestUserCookieStaysOnSite(t *testing.T) {
	o := sign_on_tester.New(t)
	assert.True(t, o.UserCookie(o.SignIn("")).SameSite == http.SameSiteLaxMode)
}

func TestScopeComesFromEnvironment(t *testing.T) {
	p := identity_server.New(t)
	r := p.Register("http://service.test/callback")
	t.Setenv(constant.AuthorizationIssuerEnvironment, p.Issuer())
	t.Setenv(constant.AuthorizationClientIdentifierEnvironment, r.Identifier)
	t.Setenv(constant.AuthorizationClientSecretEnvironment, r.Secret)
	t.Setenv(constant.AuthorizationEncryptionSecretEnvironment, "kilo")
	t.Setenv(constant.PublicLocatorEnvironment, "http://service.test")
	t.Setenv(constant.AuthorizationScopeEnvironment, "openid")
	c := client.NewEnvironment().WithReporter(memory.New())
	t.Cleanup(c.Close)
	m := http.NewServeMux()
	c.Mount(guard.New(m, []string{"lima"}))
	l, e := url.Parse(
		web_tester.Served(m, constant.SignInPath).Header().Get("Location"),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "openid", l.Query().Get(constant.ScopeField))
}
