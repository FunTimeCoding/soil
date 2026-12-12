package unit

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/unit/accepting_verifier"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/http"
	"testing"
)

func TestGuardVerifiedTokenActsAsItsPrincipal(t *testing.T) {
	m := http.NewServeMux()
	var seen *actor.Actor
	guard.New(m, []string{"alfa"}).
		WithVerifier(
			accepting_verifier.New("bravo", actor.NewService("charlie")),
		).
		Token(
			"/target",
			func(
				_ http.ResponseWriter,
				q *http.Request,
			) {
				seen = guard.Actor(q.Context(), "delta")
			},
		)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "bravo"))
	assert.String(t, "service", seen.Kind)
	assert.String(t, "charlie", seen.Identifier)
}

func TestGuardRefusedTokenIsUnauthorized(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).
		WithVerifier(
			accepting_verifier.New("bravo", actor.NewService("charlie")),
		).
		Token("/target", web_tester.Serve)
	assert.Integer(
		t,
		http.StatusUnauthorized,
		web_tester.New(t).Request(m, constant.FixtureEcho),
	)
}

func TestGuardServiceTokenOpensBesideVerifier(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).
		WithVerifier(
			accepting_verifier.New("bravo", actor.NewService("charlie")),
		).
		Token("/target", web_tester.Serve)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "alfa"))
}

func TestGuardSessionRouteTakesVerifiedToken(t *testing.T) {
	m := http.NewServeMux()
	var seen *actor.Actor
	guard.New(m, []string{"alfa"}).
		WithVerifier(
			accepting_verifier.New("bravo", actor.NewService("charlie")),
		).
		WithSession(
			func(http.HandlerFunc) http.HandlerFunc {
				return func(
					w http.ResponseWriter,
					_ *http.Request,
				) {
					w.WriteHeader(http.StatusForbidden)
				}
			},
		).
		Session(
			"/target",
			func(
				_ http.ResponseWriter,
				q *http.Request,
			) {
				seen = guard.Actor(q.Context(), "")
			},
		)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "bravo"))
	assert.String(t, "service", seen.Kind)
	assert.String(t, "charlie", seen.Identifier)
}

func TestWebOptionIssuerTurnsOnVerification(t *testing.T) {
	plain := option.New("", "alfa")
	g, release := plain.Guard(http.NewServeMux(), memory.New(), "bravo")
	t.Cleanup(release)
	assert.False(t, g.HasVerifier())
	issued := option.New("", "alfa")
	issued.Issuer = "https://issuer.test"
	h, done := issued.Guard(http.NewServeMux(), memory.New(), "bravo")
	t.Cleanup(done)
	assert.True(t, h.HasVerifier())
}

func TestWebOptionReadsIssuer(t *testing.T) {
	t.Setenv(constant.ServiceTokenEnvironment, "alfa")
	t.Setenv(constant.AuthorizationIssuerEnvironment, "https://issuer.test")
	a := argument.NewSimple("bravo")
	a.Web()
	w := option.New("", "")
	w.Read(a)
	assert.String(t, "https://issuer.test", w.Issuer)
}

func TestGuardVerifiedTokenReachesRoute(t *testing.T) {
	m := http.NewServeMux()
	var seen string
	guard.New(m, []string{"alfa"}).
		WithVerifier(
			accepting_verifier.New("bravo", actor.NewUser("charlie")),
		).
		Token(
			"/target",
			func(
				_ http.ResponseWriter,
				q *http.Request,
			) {
				seen = guard.AccessToken(q.Context())
			},
		)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "bravo"))
	assert.String(t, "bravo", seen)
}

func TestGuardServiceTokenNotPassedOn(t *testing.T) {
	m := http.NewServeMux()
	seen := "delta"
	guard.New(m, []string{"alfa"}).
		WithVerifier(
			accepting_verifier.New("bravo", actor.NewUser("charlie")),
		).
		Token(
			"/target",
			func(
				_ http.ResponseWriter,
				q *http.Request,
			) {
				seen = guard.AccessToken(q.Context())
			},
		)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "alfa"))
	assert.String(t, "", seen)
}
