package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unreadable_body"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/failing_dialer"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLostConnectionIsDropped(t *testing.T) {
	d := failing_dialer.New(errors.New(errorsConstant.ConnectionLost))
	owned := requester.New(locator.New("foxtrot.example")).
		WithClient(d.Client()).
		WithBackoff(0)
	defer owned.Close()
	_, e := owned.Bytes(
		t.Context(),
		request.Get("/wiki/rest/api/content/search"),
	)
	assert.True(t, dropped.Is(e))
	assert.String(t, "foxtrot.example: connection dropped", e.Error())
}

func TestBrokenBodyIsUnreadable(t *testing.T) {
	s := httptest.NewServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.Header().Set("Content-Length", "100")
				_, e := w.Write([]byte("alfa"))
				soilErrors.PanicOnError(e)
			},
		),
	)
	defer s.Close()
	_, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.Get("/bravo"),
	)
	assert.True(t, unreadable_body.Is(e))
	assert.StringContains(t, "/bravo: body broke off", e.Error())
}

func TestRefusalLeavesQueryOut(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithStatus(http.StatusNotFound))
	_, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.Absolute(join.Empty(s.URL, "/missing?api_key=secret")),
	)
	assert.True(t, not_found.Is(e))
	assert.StringNotContains(t, "secret", e.Error())
}
