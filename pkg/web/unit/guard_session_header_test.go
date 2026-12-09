package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/claude_session"
	"github.com/funtimecoding/soil/pkg/web/unit/accepting_verifier"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuardServiceTokenWithSessionActsAsSession(t *testing.T) {
	m := http.NewServeMux()
	var seen *actor.Actor
	guard.New(m, []string{"alfa"}).Token(
		"/target",
		func(
			_ http.ResponseWriter,
			q *http.Request,
		) {
			seen = guard.Actor(q.Context(), "Lima")
		},
	)
	q := httptest.NewRequest(http.MethodGet, "/target", nil)
	assert.FatalOnError(
		t,
		claude_session.New("Kilo", bearer.New("alfa")).Authorize(q),
	)
	w := httptest.NewRecorder()
	m.ServeHTTP(w, q)
	assert.Integer(t, http.StatusOK, w.Code)
	assert.Any(t, actor.NewSession("Kilo"), seen)
}

func TestGuardVerifiedTokenWithSessionActsAsSession(t *testing.T) {
	m := http.NewServeMux()
	var seen *actor.Actor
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
				seen = guard.Actor(q.Context(), "")
			},
		)
	q := httptest.NewRequest(http.MethodGet, "/target", nil)
	assert.FatalOnError(
		t,
		claude_session.New("Kilo", bearer.New("bravo")).Authorize(q),
	)
	w := httptest.NewRecorder()
	m.ServeHTTP(w, q)
	assert.Integer(t, http.StatusOK, w.Code)
	assert.Any(t, actor.NewSession("Kilo"), seen)
}

func TestGuardActorIgnoresUnprovenSessionHeader(t *testing.T) {
	q := httptest.NewRequest(http.MethodPost, "/cover", nil)
	q.Header.Set(constant.ClaudeSessionHeader, "Kilo")
	assert.Any(t, actor.NewNone(), guard.Actor(q.Context(), ""))
}
