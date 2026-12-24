package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/http"
	"testing"
)

func TestTokenRejectsMissingBearer(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).Token("GET /target", web_tester.Serve)
	assert.Integer(t, http.StatusUnauthorized, web_tester.New(t).Request(m, ""))
}

func TestTokenRejectsWrongBearer(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).Token("GET /target", web_tester.Serve)
	assert.Integer(
		t,
		http.StatusUnauthorized,
		web_tester.New(t).Request(m, "bravo"),
	)
}

func TestTokenAcceptsBearer(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).Token("GET /target", web_tester.Serve)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "alfa"))
}

func TestTokenAcceptsRotationSibling(t *testing.T) {
	m := http.NewServeMux()
	g := guard.New(m, []string{"alfa", "bravo"})
	g.Token("GET /target", web_tester.Serve)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "alfa"))
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "bravo"))
}

func TestOpenPassesWithoutBearer(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).Open("GET /target", web_tester.Serve)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, ""))
}

func TestSessionUsesMiddleware(t *testing.T) {
	m := http.NewServeMux()
	called := false
	guard.New(m, []string{"alfa"}).WithSession(
		func(next http.HandlerFunc) http.HandlerFunc {
			return func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				called = true
				next(w, q)
			}
		},
	).Session("GET /target", web_tester.Serve)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, ""))
	assert.True(t, called)
}

func TestSessionAcceptsServiceBearerWithoutSigningIn(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).WithSession(web_tester.Refuse).Session(
		"GET /target",
		web_tester.Serve,
	)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "alfa"))
	assert.Integer(t, http.StatusFound, web_tester.New(t).Request(m, ""))
}

func TestSessionWithWrongBearerStillNeedsSignIn(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).WithSession(web_tester.Refuse).Session(
		"GET /target",
		web_tester.Serve,
	)
	assert.Integer(t, http.StatusFound, web_tester.New(t).Request(m, "bravo"))
}

func TestSessionOrOpenNeedsSignInWhereThereIsSignOn(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).WithSession(web_tester.Refuse).SessionOrOpen(
		"GET /target",
		web_tester.Serve,
	)
	assert.Integer(t, http.StatusFound, web_tester.New(t).Request(m, ""))
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "alfa"))
}

func TestSessionOrOpenIsOpenWithoutSignOn(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).SessionOrOpen(
		"GET /target",
		web_tester.Serve,
	)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, ""))
}

func TestSessionWithoutMiddlewarePanics(t *testing.T) {
	assert.Panic(
		t,
		func() {
			guard.New(http.NewServeMux(), []string{"alfa"}).Session(
				"GET /target",
				web_tester.Serve,
			)
		},
	)
}

func TestSignedInHookWithoutSignOnPanics(t *testing.T) {
	assert.Panic(
		t,
		func() {
			guard.New(http.NewServeMux(), []string{"alfa"}).Authenticated(
				func(context.Context, *signed_user.User) error { return nil },
			)
		},
	)
}

func TestTokenlessGuardRefusesEveryProtectedRoute(t *testing.T) {
	tokenless := func() *guard.Mux {
		return guard.New(http.NewServeMux(), nil).WithSession(
			func(next http.HandlerFunc) http.HandlerFunc { return next },
		)
	}
	assert.Panic(
		t,
		func() { tokenless().Token("GET /target", web_tester.Serve) },
	)
	assert.Panic(
		t,
		func() { tokenless().Session("GET /target", web_tester.Serve) },
	)
	m := http.NewServeMux()
	guard.New(m, nil).Open("GET /target", web_tester.Serve)
	assert.Integer(t, http.StatusOK, web_tester.Served(m, "/target").Code)
	assert.Integer(
		t,
		http.StatusNotFound,
		web_tester.Served(m, constant.ReachablePath).Code,
	)
}
