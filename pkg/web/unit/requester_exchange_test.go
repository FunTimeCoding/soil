package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/basic"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestExchangeAnswersRefusalAsResponse(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusUnauthorized),
	)
	r, e := requester_tester.New(t, s.URL).Exchange(
		t.Context(),
		request.Get("/alfa"),
	)
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	assert.Integer(t, http.StatusUnauthorized, r.StatusCode)
}

func TestExchangeFollowsRedirect(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusFound, http.StatusOK),
		upstream_server.WithHeader(http.Header{"Location": {"/bravo"}}),
	)
	r, e := requester_tester.New(t, s.URL).Exchange(
		t.Context(),
		request.Get("/alfa"),
	)
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	assert.Integer(t, http.StatusOK, r.StatusCode)
	assert.Integer(t, 2, s.Count())
}

func TestHaltRedirectsAnswersRedirectItself(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusFound, http.StatusOK),
		upstream_server.WithHeader(http.Header{"Location": {"/bravo"}}),
	)
	r, e := requester_tester.New(t, s.URL).Exchange(
		t.Context(),
		request.Get("/alfa").HaltRedirects(),
	)
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	assert.Integer(t, http.StatusFound, r.StatusCode)
	assert.String(t, "/bravo", r.Header.Get("Location"))
	assert.Integer(t, 1, s.Count())
}

func TestExchangeSendsOnceWithoutRetry(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(
			http.StatusServiceUnavailable,
			http.StatusOK,
		),
	)
	r, e := requester_tester.New(t, s.URL).Exchange(
		t.Context(),
		request.Get("/alfa"),
	)
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	assert.Integer(t, http.StatusServiceUnavailable, r.StatusCode)
	assert.Integer(t, 1, s.Count())
}

func TestExchangeBuildsLikeSend(t *testing.T) {
	s := upstream_server.New(t)
	r, e := requester_tester.New(t, s.URL).
		WithHeader(constant.AcceptHeader, "text/css").
		WithAuthorizer(basic.New("charlie", "delta")).
		Exchange(t.Context(), request.Get("/alfa").WithParameter("page", "2"))
	assert.FatalOnError(t, e)
	errors.LogClose(r.Body)
	q := s.Last()
	assert.String(t, "/alfa", q.URL.Path)
	assert.String(t, "2", q.URL.Query().Get("page"))
	assert.String(t, "text/css", q.Header.Get(constant.AcceptHeader))
	user, _, _ := q.BasicAuth()
	assert.String(t, "charlie", user)
}

func TestExchangeClassifiesTransportFailure(t *testing.T) {
	_, e := requester_tester.New(t, "http://127.0.0.1:1").
		Exchange(t.Context(), request.Get("/alfa"))
	assert.True(t, unreachable.Is(e))
}
