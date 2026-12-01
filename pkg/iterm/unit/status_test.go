package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/iterm/unit/iterm_tester"
	"net/http"
	"testing"
)

func TestUnknownKeyIsValidation(t *testing.T) {
	e := iterm_tester.New(
		t,
		http.StatusUnprocessableEntity,
		`{"error": "unknown key: alfa. valid keys: enter, tab"}`,
	).SendKey("bravo", "alfa")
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
	).SendKey("bravo", "enter")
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
	).CreateTab()
	assert.True(t, unavailable.Is(e))
	assert.String(
		t,
		"create tab: iterm bridge status: 503: no window",
		e.Error(),
	)
}

func TestMalformedRequestIsFault(t *testing.T) {
	e := iterm_tester.New(
		t,
		http.StatusBadRequest,
		`{"error": "invalid JSON"}`,
	).SendKey("bravo", "enter")
	assert.True(t, unexpected.Is(e))
	assert.String(
		t,
		"send key: iterm bridge status: 400: invalid JSON",
		e.Error(),
	)
}
