package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/sublime/unit/sublime_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestUnknownViewIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(`{"error": "view not found"}`),
	)
	_, e := sublime_tester.New(t, s.URL).View(t.Context(), 7)
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		"read view: sublime plugin status: 404: view not found",
		e.Error(),
	)
}

func TestMissingStringIsValidation(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusBadRequest),
		upstream_server.WithAnswer(
			`{"error": "old_string not found in buffer"}`,
		),
	)
	_, e := sublime_tester.New(t, s.URL).EditView(
		t.Context(),
		7,
		"alfa",
		"bravo",
		false,
	)
	assert.True(t, validation.Is(e))
	assert.String(t, "edit view: old_string not found in buffer", e.Error())
}

func TestAmbiguousEditIsConflict(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusConflict),
		upstream_server.WithAnswer(
			`{"error": "old_string matches multiple times; use replace_all"}`,
		),
	)
	_, e := sublime_tester.New(t, s.URL).EditView(
		t.Context(),
		7,
		"alfa",
		"bravo",
		false,
	)
	assert.True(t, conflict.Is(e))
	assert.String(
		t,
		"edit view: sublime plugin status: 409: old_string matches multiple times; use replace_all",
		e.Error(),
	)
}

func TestUnknownStatusIsFault(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusInternalServerError),
		upstream_server.WithAnswer(`{"error": "boom"}`),
	)
	e := sublime_tester.New(t, s.URL).CloseView(t.Context(), 7)
	assert.True(t, unexpected.Is(e))
}

func TestCancelledCallerNeverReachesSublime(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{"views":[]}`))
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := sublime_tester.New(t, s.URL).Views(x)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}
