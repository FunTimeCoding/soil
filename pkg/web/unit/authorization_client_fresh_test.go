package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/unit/sign_on_tester"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestFreshPageSendsStaleSignInBackWithMaximumAge(t *testing.T) {
	o := sign_on_tester.New(t)
	page := o.FreshPage(http.MethodGet, o.SignedCookie(time.Hour))
	assert.Integer(t, http.StatusFound, page.Status)
	assert.String(t, "/sign-in?max_age=300&return=%2Ffresh", page.Location)
}

func TestFreshPageSendsSignInWithoutTimeBack(t *testing.T) {
	o := sign_on_tester.New(t)
	page := o.FreshPage(
		http.MethodGet,
		o.Party.Cookie(
			signed_user.New("golf", "", "", "", time.Now().Add(time.Hour)),
		),
	)
	assert.Integer(t, http.StatusFound, page.Status)
}

func TestFreshPageRefusesStalePost(t *testing.T) {
	o := sign_on_tester.New(t)
	page := o.FreshPage(http.MethodPost, o.SignedCookie(time.Hour))
	assert.Integer(t, http.StatusForbidden, page.Status)
	assert.StringContains(t, "needs a recent sign-in", page.Body)
}

func TestFreshPageOpensRecentSignIn(t *testing.T) {
	o := sign_on_tester.New(t)
	page := o.FreshPage(http.MethodGet, o.SignedCookie(time.Minute))
	assert.Integer(t, http.StatusOK, page.Status)
	assert.String(t, "golf", page.Body)
}

func TestSignInAsksProviderForMaximumAge(t *testing.T) {
	o := sign_on_tester.New(t)
	l, e := url.Parse(o.StartFresh(5 * time.Minute).Location)
	assert.FatalOnError(t, e)
	assert.String(t, "300", l.Query().Get(constant.MaximumAgeParameter))
}

func TestPlainSignInAsksNoMaximumAge(t *testing.T) {
	l, e := url.Parse(sign_on_tester.New(t).Start("").Location)
	assert.FatalOnError(t, e)
	assert.String(t, "", l.Query().Get(constant.MaximumAgeParameter))
}

func TestRecentProviderSignInOpensFreshPage(t *testing.T) {
	o := sign_on_tester.New(t, identity_server.WithAuthenticationTime(0))
	back := o.SignInFresh(5 * time.Minute)
	assert.Integer(t, http.StatusFound, back.Status)
	assert.String(t, "/fresh", back.Location)
	page := o.FreshPage(http.MethodGet, o.UserCookie(back))
	assert.Integer(t, http.StatusOK, page.Status)
}

func TestProviderWithoutAuthenticationTimeRefusedForFreshPage(t *testing.T) {
	back := sign_on_tester.New(t).SignInFresh(5 * time.Minute)
	assert.Integer(t, http.StatusUnauthorized, back.Status)
	assert.StringContains(t, "did not confirm a recent sign-in", back.Body)
}

func TestOldProviderSignInRefusedForFreshPage(t *testing.T) {
	back := sign_on_tester.New(
		t,
		identity_server.WithAuthenticationTime(time.Hour),
	).SignInFresh(5 * time.Minute)
	assert.Integer(t, http.StatusUnauthorized, back.Status)
}

func TestPlainSignInIgnoresOldAuthenticationTime(t *testing.T) {
	back := sign_on_tester.New(
		t,
		identity_server.WithAuthenticationTime(time.Hour),
	).SignIn("")
	assert.Integer(t, http.StatusFound, back.Status)
}
