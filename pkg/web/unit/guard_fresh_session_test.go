package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/http"
	"testing"
	"time"
)

func TestFreshSessionServiceBearerStillNeedsSignIn(t *testing.T) {
	m := http.NewServeMux()
	guard.New(m, []string{"alfa"}).WithFreshSession(
		func(_ time.Duration, next http.HandlerFunc) http.HandlerFunc {
			return web_tester.Refuse(next)
		},
	).FreshSession("GET /target", time.Minute, web_tester.Serve)
	assert.Integer(t, http.StatusFound, web_tester.New(t).Request(m, "alfa"))
}

func TestFreshSessionHandsItsBoundToCheck(t *testing.T) {
	m := http.NewServeMux()
	var bound time.Duration
	guard.New(m, []string{"alfa"}).WithFreshSession(
		func(within time.Duration, next http.HandlerFunc) http.HandlerFunc {
			bound = within

			return next
		},
	).FreshSession("GET /target", 7*time.Minute, web_tester.Serve)
	assert.Integer(t, http.StatusOK, web_tester.New(t).Request(m, ""))
	assert.Duration(t, 7*time.Minute, bound)
}

func TestFreshSessionWithoutCheckPanics(t *testing.T) {
	assert.Panic(
		t,
		func() {
			guard.New(http.NewServeMux(), []string{"alfa"}).FreshSession(
				"GET /target",
				time.Minute,
				web_tester.Serve,
			)
		},
	)
}
