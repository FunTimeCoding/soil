package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/authorization_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequireHandsSignedInUserOn(t *testing.T) {
	c := authorization_tester.Client(t, "https://service.test/callback")
	t.Cleanup(c.Close)
	var seen *signed_user.User
	var subject string
	q := httptest.NewRequest(http.MethodGet, "/target", nil)
	q.AddCookie(
		c.UserCookie(
			signed_user.New(
				"alfa",
				"Alfa Bravo",
				"alfa",
				"alfa@example.test",
				time.Now().Add(time.Hour),
			),
		),
	)
	c.Require(
		func(
			_ http.ResponseWriter,
			r *http.Request,
		) {
			seen = guard.User(r)
			subject = guard.Subject(r)
		},
	)(httptest.NewRecorder(), q)
	assert.String(t, "alfa", subject)
	assert.FatalNotNil(t, seen)
	assert.String(t, "Alfa Bravo", seen.Name)
	assert.String(t, "alfa@example.test", seen.Mail)
}

func TestRequireSendsExpiredUserToSignIn(t *testing.T) {
	c := authorization_tester.Client(t, "https://service.test/callback")
	t.Cleanup(c.Close)
	reached := false
	q := httptest.NewRequest(http.MethodGet, "/target", nil)
	q.AddCookie(
		c.UserCookie(
			signed_user.New(
				"charlie",
				"",
				"",
				"",
				time.Now().Add(-time.Minute),
			),
		),
	)
	w := httptest.NewRecorder()
	c.Require(
		func(
			http.ResponseWriter,
			*http.Request,
		) {
			reached = true
		},
	)(w, q)
	assert.False(t, reached)
	assert.Integer(t, http.StatusFound, w.Code)
}
