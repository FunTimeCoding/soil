package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/unit/failing_writer"
	"github.com/funtimecoding/soil/pkg/web/unit/view_tester"
	"maragu.dev/gomponents"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecoveredNotFoundAnswersItsStatus(t *testing.T) {
	r := memory.New()
	wrapped := view_tester.New().Recovery(r)(
		http.HandlerFunc(
			func(
				http.ResponseWriter,
				*http.Request,
			) {
				panic(not_found.Format("paper alfa"))
			},
		),
	)
	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	assert.Integer(t, http.StatusNotFound, recorder.Code)
	assert.StringContains(t, "paper alfa", recorder.Body.String())
	assert.StringContains(t, "<nav", recorder.Body.String())
	assert.Count(t, 0, r.Events())
}

func TestRecoveredConflictFragmentKeepsItsHeader(t *testing.T) {
	wrapped := view_tester.New().Recovery(memory.New())(
		http.HandlerFunc(
			func(
				http.ResponseWriter,
				*http.Request,
			) {
				panic(conflict.Format("already accepted"))
			},
		),
	)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, constant.RootPath, nil)
	request.Header.Set(constant.ExtendedRequestHeader, "true")
	wrapped.ServeHTTP(recorder, request)
	assert.Integer(t, http.StatusConflict, recorder.Code)
	assert.String(
		t,
		"true",
		recorder.Header().Get(constant.NotificationItemHeader),
	)
}

func TestRenderToClientThatLeftIsNotCaptured(t *testing.T) {
	r := memory.New()
	v := view_tester.New()
	wrapped := v.Recovery(r)(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				v.RenderPage(w, "alfa", constant.RootPath)
			},
		),
	)
	w := failing_writer.New(failing_writer.BrokenPipe())
	wrapped.ServeHTTP(
		w,
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	assert.Count(t, 0, r.Events())
	assert.Integer(t, 1, w.Writes)
}

func TestPushToClientThatLeftIsNotCaptured(t *testing.T) {
	r := memory.New()
	wrapped := view_tester.New().Recovery(r)(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				layout.PushEvent(w, "alfa", gomponents.Text("bravo"))
			},
		),
	)
	wrapped.ServeHTTP(
		failing_writer.New(failing_writer.BrokenPipe()),
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	assert.Count(t, 0, r.Events())
}

func TestRenderWriteFaultIsStillCaptured(t *testing.T) {
	r := memory.New()
	v := view_tester.New()
	wrapped := v.Recovery(r)(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				v.RenderPage(w, "alfa", constant.RootPath)
			},
		),
	)
	wrapped.ServeHTTP(
		failing_writer.New(errors.New("disk full")),
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	assert.Count(t, 1, r.Events())
}

func TestRecoveredUnclassifiedErrorStaysFaultAndIsCaptured(t *testing.T) {
	r := memory.New()
	wrapped := view_tester.New().Recovery(r)(
		http.HandlerFunc(
			func(
				http.ResponseWriter,
				*http.Request,
			) {
				panic(errors.New("store failed"))
			},
		),
	)
	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	assert.Integer(t, http.StatusInternalServerError, recorder.Code)
	assert.Count(t, 1, r.Events())
}
