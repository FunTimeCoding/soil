package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestRequestWithCloseAsksServerToClose(t *testing.T) {
	s := upstream_server.New(t)
	r, e := requester_tester.New(t, s.URL).Send(
		t.Context(),
		request.Get("/alfa").WithClose(),
	)
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	assert.True(t, s.Last().Close)
}

func TestRequestCarriesItsCookies(t *testing.T) {
	s := upstream_server.New(t)
	r, e := requester_tester.New(t, s.URL).Exchange(
		t.Context(),
		request.Get("/alfa").
			WithCookie(&http.Cookie{Name: "bravo", Value: "charlie"}).
			WithCookie(&http.Cookie{Name: "delta", Value: "echo"}),
	)
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	assert.String(
		t,
		"bravo=charlie; delta=echo",
		s.Last().Header.Get(constant.CookieHeader),
	)
}

func TestRequestKeepsConnectionByDefault(t *testing.T) {
	s := upstream_server.New(t)
	r, e := requester_tester.New(t, s.URL).Send(
		t.Context(),
		request.Get("/alfa"),
	)
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	assert.False(t, s.Last().Close)
}

func TestRequestRefusesGetWithBody(t *testing.T) {
	s := upstream_server.New(t)
	_, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.Get("/alfa").WithNotation(map[string]string{"name": "bravo"}),
	)
	assert.True(t, unexpected.Is(e))
	assert.Integer(t, 0, s.Count())
}
