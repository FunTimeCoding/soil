package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/view"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFaviconIsLinkedFromHead(t *testing.T) {
	i := identity.New("test", "test tool", "test")
	assert.StringContains(
		t,
		`<link rel="icon" type="image/svg+xml" href="/favicon.ico">`,
		web_tester.RenderBrand(layout.New(i, "", []byte("<svg/>"))),
	)
	assert.StringNotContains(
		t,
		`rel="icon"`,
		web_tester.RenderBrand(layout.New(i, "", nil)),
	)
}

func TestViewServesFaviconItHolds(t *testing.T) {
	i := identity.New("test", "test tool", "test")
	r := httptest.NewRecorder()
	view.New(layout.New(i, "", []byte("<svg/>"))).Favicon(
		r,
		httptest.NewRequest(http.MethodGet, constant.FaviconPath, nil),
	)
	assert.Integer(t, http.StatusOK, r.Code)
	assert.String(
		t,
		"image/svg+xml",
		r.Header().Get(constant.ContentTypeHeader),
	)
	assert.String(t, "<svg/>", r.Body.String())
	none := httptest.NewRecorder()
	view.New(layout.New(i, "", nil)).Favicon(
		none,
		httptest.NewRequest(http.MethodGet, constant.FaviconPath, nil),
	)
	assert.Integer(t, http.StatusNotFound, none.Code)
}
