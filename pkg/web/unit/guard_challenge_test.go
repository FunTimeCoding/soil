package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuardChallengedRefusalCarriesChallenge(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).ChallengedMount(
		"/target",
		http.HandlerFunc(web_tester.Serve),
		"Bearer bravo",
	)
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/target", nil))
	assert.Integer(t, http.StatusUnauthorized, w.Code)
	assert.String(t, "Bearer bravo", w.Header().Get(constant.ChallengeHeader))
}

func TestGuardChallengedMountOpensWithToken(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).ChallengedMount(
		"/target",
		http.HandlerFunc(web_tester.Serve),
		"Bearer bravo",
	)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, "alfa"))
}

func TestGuardTokenRefusalUnchallenged(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).Token("/target", web_tester.Serve)
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/target", nil))
	assert.Integer(t, http.StatusUnauthorized, w.Code)
	assert.String(t, "", w.Header().Get(constant.ChallengeHeader))
}
