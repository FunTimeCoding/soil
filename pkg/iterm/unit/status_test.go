package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/iterm"
	"github.com/funtimecoding/soil/pkg/iterm/unit/iterm_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"strings"
	"testing"
)

func TestUnknownKeyIsValidation(t *testing.T) {
	e := iterm_tester.New(
		t,
		http.StatusUnprocessableEntity,
		`{"error": "unknown key: alfa. valid keys: enter, tab"}`,
	).SendKey(t.Context(), "bravo", "alfa")
	assert.True(t, validation.Is(e))
	assert.String(
		t,
		"send key: unknown key: alfa. valid keys: enter, tab",
		e.Error(),
	)
}

func TestKeyToUnknownSessionIsNotFound(t *testing.T) {
	e := iterm_tester.New(
		t,
		http.StatusNotFound,
		`{"error": "session not found"}`,
	).SendKey(t.Context(), "bravo", "enter")
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		"send key: iterm bridge status: 404: session not found",
		e.Error(),
	)
}

func TestTabWithoutWindowIsUnavailable(t *testing.T) {
	_, e := iterm_tester.New(
		t,
		http.StatusServiceUnavailable,
		`{"error": "no window"}`,
	).CreateTab(t.Context())
	assert.True(t, unavailable.Is(e))
	assert.String(
		t,
		"create tab: iterm bridge status: 503: no window",
		e.Error(),
	)
}

func TestCancelledCallerNeverReachesIterm(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{"sessions":[]}`))
	c := iterm.New(iterm.WithHost(strings.TrimPrefix(s.URL, "http://")))
	defer c.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := c.Sessions(x)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}

func TestMalformedRequestIsFault(t *testing.T) {
	e := iterm_tester.New(
		t,
		http.StatusBadRequest,
		`{"error": "invalid JSON"}`,
	).SendKey(t.Context(), "bravo", "enter")
	assert.True(t, unexpected.Is(e))
	assert.String(
		t,
		"send key: iterm bridge status: 400: invalid JSON",
		e.Error(),
	)
}
