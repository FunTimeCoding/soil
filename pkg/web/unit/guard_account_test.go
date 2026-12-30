package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/unit/accepting_verifier"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuardAccountMountOpensItsRouteAlone(t *testing.T) {
	m := http.NewServeMux()
	var seen *actor.Actor
	serve := func(
		_ http.ResponseWriter,
		q *http.Request,
	) {
		seen = guard.Actor(q.Context(), "")
	}
	g := guard.New(m, []string{"alfa"})
	g.Token(constant.InterfacePath, serve)
	g.AccountMount(
		"/api/account/",
		accepting_verifier.New("bravo", actor.NewService("charlie")),
		http.HandlerFunc(serve),
	)
	status := func(
		path string,
		token string,
	) int {
		seen = nil
		q := httptest.NewRequest(http.MethodGet, path, nil)

		if token != "" {
			web.Bearer(q, token)
		}

		r := httptest.NewRecorder()
		m.ServeHTTP(r, q)

		return r.Code
	}
	assert.Integer(t, http.StatusOK, status("/api/account/target", "bravo"))
	assert.String(t, "service", seen.Kind)
	assert.String(t, "charlie", seen.Identifier)
	assert.Integer(t, http.StatusOK, status("/api/account/target", "alfa"))
	assert.Integer(
		t,
		http.StatusNoContent,
		status(constant.ReachablePath, "bravo"),
	)
	assert.Integer(
		t,
		http.StatusNoContent,
		status(constant.ReachablePath, "alfa"),
	)

	for _, path := range []string{
		"/api/target",
		"/api/accountant",
		"/api/account/../target",
	} {
		assert.True(t, status(path, "bravo") != http.StatusOK)
		assert.Nil(t, seen)
	}

	for _, token := range []string{"", "delta"} {
		assert.Integer(
			t,
			http.StatusUnauthorized,
			status("/api/account/target", token),
		)
		assert.Integer(
			t,
			http.StatusUnauthorized,
			status(constant.ReachablePath, token),
		)
	}
}
