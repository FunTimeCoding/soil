package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/web/unit/view_tester"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAnswerFormBouncesRefusalBackWithValues(t *testing.T) {
	r := memory.New()
	recorder := httptest.NewRecorder()
	view_tester.New().AnswerForm(
		recorder,
		httptest.NewRequest(http.MethodPost, "/alfa", nil),
		r,
		validation.New("name is required"),
		"/alfa",
		url.Values{"name": {"bravo"}},
	)
	assert.Integer(t, http.StatusSeeOther, recorder.Code)
	assert.StringContains(
		t,
		"name+is+required",
		recorder.Header().Get("Location"),
	)
	assert.StringContains(t, "name=bravo", recorder.Header().Get("Location"))
	assert.Count(t, 0, r.Events())
}

func TestAnswerFormBouncesUnavailablePeerBack(t *testing.T) {
	r := memory.New()
	recorder := httptest.NewRecorder()
	view_tester.New().AnswerForm(
		recorder,
		httptest.NewRequest(http.MethodPost, "/alfa", nil),
		r,
		unavailable.Format("goalfa unreachable"),
		"/alfa",
		nil,
	)
	assert.Integer(t, http.StatusSeeOther, recorder.Code)
	assert.Count(t, 0, r.Events())
}

func TestAnswerFormShowsFaultAndReportsIt(t *testing.T) {
	r := memory.New()
	recorder := httptest.NewRecorder()
	view_tester.New().AnswerForm(
		recorder,
		httptest.NewRequest(http.MethodPost, "/alfa", nil),
		r,
		errors.New("store broken"),
		"/alfa",
		url.Values{"name": {"bravo"}},
	)
	assert.Integer(t, http.StatusInternalServerError, recorder.Code)
	assert.Count(t, 1, r.Events())
}

func TestAnswerIdentifiedFormBouncesToItsForm(t *testing.T) {
	r := memory.New()
	recorder := httptest.NewRecorder()
	view_tester.New().AnswerIdentifiedForm(
		recorder,
		httptest.NewRequest(http.MethodPost, "/alfa", nil),
		r,
		validation.New("name is required"),
		"/alfa",
		"charlie",
		nil,
	)
	assert.Integer(t, http.StatusSeeOther, recorder.Code)
	assert.StringContains(t, "charlie", recorder.Header().Get("Location"))
	assert.Count(t, 0, r.Events())
}
