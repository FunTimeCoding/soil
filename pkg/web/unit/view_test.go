package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/unit/view_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecoveryPage(t *testing.T) {
	v := view_tester.New()
	wrapped := v.Recovery(memory.New())(http.HandlerFunc(web_tester.PanicServe))
	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	assert.Integer(t, http.StatusInternalServerError, recorder.Code)
	body := recorder.Body.String()
	assert.True(t, strings.Contains(body, "notification-error"))
	assert.True(t, strings.Contains(body, "store failed"))
	assert.True(t, strings.Contains(body, "<nav"))
}

func TestBrandLinksHome(t *testing.T) {
	body := web_tester.RenderBrand(
		layout.New(identity.New("test", "test tool", "test"), "", nil),
	)
	assert.True(
		t,
		strings.Contains(body, `<a href="/"><strong>test</strong></a>`),
	)
	assert.True(t, !strings.Contains(body, "connection-dot"))
}

func TestLiveBrandCarriesConnectionDot(t *testing.T) {
	body := web_tester.RenderBrand(
		layout.New(identity.New("test", "test tool", "test"), "", nil).
			WithLiveEndpoint(constant.LivePath),
	)
	assert.True(
		t,
		strings.Contains(
			body,
			`<a href="/"><span id="connection" class="connection-dot disconnected">`,
		),
	)
	assert.True(t, strings.Contains(body, "htmx:sseOpen"))
}

func TestRenderPageWithSummary(t *testing.T) {
	recorder := httptest.NewRecorder()
	view_tester.New().RenderSummaryPage(
		recorder,
		"Dashboard",
		constant.RootPath,
		[]string{"24 services", "2 drift"},
		html.H3(gomponents.Text("Fleet")),
	)
	body := recorder.Body.String()
	assert.True(t, strings.Contains(body, "24 services · 2 drift"))
	assert.True(
		t,
		strings.Index(body, "24 services") < strings.Index(body, "<h3>"),
	)
}

func TestRecoveryFragment(t *testing.T) {
	v := view_tester.New()
	wrapped := v.Recovery(memory.New())(http.HandlerFunc(web_tester.PanicServe))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, constant.RootPath, nil)
	request.Header.Set(constant.ExtendedRequestHeader, "true")
	wrapped.ServeHTTP(recorder, request)
	assert.Integer(t, http.StatusInternalServerError, recorder.Code)
	assert.String(
		t,
		"true",
		recorder.Header().Get(constant.NotificationItemHeader),
	)
	body := recorder.Body.String()
	assert.True(t, strings.Contains(body, "notification-error"))
	assert.True(t, !strings.Contains(body, "<nav"))
}
