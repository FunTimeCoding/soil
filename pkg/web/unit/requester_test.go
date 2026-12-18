package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/basic"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/query"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/types/renewing_authorizer"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"net/url"
	"testing"
)

func TestNotationSendsAgentHeaderAndAuthorization(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{"name":"alfa"}`))
	var out requester_tester.Named
	e := requester_tester.New(t, s.URL).
		WithUserAgent("bravo/1.0").
		WithHeader(constant.AcceptHeader, "text/css").
		WithAuthorizer(basic.New("charlie", "delta")).
		Notation(
			t.Context(),
			request.Get("/items").WithParameter("page", "2"),
			&out,
		)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", out.Name)
	r := s.Last()
	assert.String(t, "/items", r.URL.Path)
	assert.String(t, "2", r.URL.Query().Get("page"))
	assert.String(t, "bravo/1.0", r.Header.Get(constant.UserAgentHeader))
	assert.String(t, "text/css", r.Header.Get(constant.AcceptHeader))
	user, password, _ := r.BasicAuth()
	assert.String(t, "charlie", user)
	assert.String(t, "delta", password)
}

func TestMissingIsNotFound(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithStatus(http.StatusNotFound))
	_, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.Get("/missing"),
	)
	assert.True(t, not_found.Is(e))
}

func TestRefusalCarriesSitesReason(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusBadRequest),
		upstream_server.WithAnswer(`{"message":"quota spent"}`),
	)
	_, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.Get("/items"),
	)
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "status: 400: quota spent", e.Error())
}

func TestRefusalCanBeReadBySite(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusBadRequest),
		upstream_server.WithAnswer("spent"),
	)
	_, e := requester_tester.New(t, s.URL).
		WithRefusal(
			func(
				status int,
				body []byte,
			) error {
				return validation.New("site says %s", body)
			},
		).
		Bytes(t.Context(), request.Get("/items"))
	assert.True(t, validation.Is(e))
	assert.String(t, "site says spent", e.Error())
}

func TestTransportFailureHidesKey(t *testing.T) {
	s := upstream_server.New(t)
	r := requester_tester.New(t, s.URL)
	r.WithAuthorizer(query.New(url.Values{"api_key": {"secret"}}))
	s.Close()
	_, e := r.Bytes(t.Context(), request.Get("/items"))
	assert.True(t, unreachable.Is(e))
	assert.StringNotContains(t, "secret", e.Error())
}

func TestGetRetriesTransientStatus(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(
			http.StatusServiceUnavailable,
			http.StatusOK,
		),
		upstream_server.WithAnswer("alfa"),
	)
	b, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.Get("/items"),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", string(b))
	assert.Integer(t, 2, s.Count())
}

func TestPostIsSentOnce(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusServiceUnavailable),
	)
	_, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.PostForm("/items", url.Values{"name": {"alfa"}}),
	)
	assert.True(t, unavailable.Is(e))
	assert.Integer(t, 1, s.Count())
}

func TestUnauthorizedRenewsOnce(t *testing.T) {
	a := renewing_authorizer.New("stale")
	var out requester_tester.Named
	s := upstream_server.New(
		t,
		upstream_server.WithAuthorization("Bearer fresh"),
		upstream_server.WithAnswer(`{"name":"alfa"}`),
	)
	e := requester_tester.New(t, s.URL).
		WithAuthorizer(a).
		Notation(t.Context(), request.Get("/items"), &out)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", out.Name)
	assert.Integer(t, 1, a.Renewed)
}

func TestSecondUnauthorizedIsReturned(t *testing.T) {
	a := renewing_authorizer.New("stale")
	s := upstream_server.New(
		t,
		upstream_server.WithAuthorization("Bearer never"),
		upstream_server.WithAnswer(`{"name":"alfa"}`),
	)
	_, e := requester_tester.New(t, s.URL).
		WithAuthorizer(a).
		Bytes(t.Context(), request.Get("/items"))
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "status: 401", e.Error())
	assert.Integer(t, 1, a.Renewed)
}

func TestAbsoluteLocatorLeavesBase(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	owned := requester.New(locator.New("unused.example"))
	defer owned.Close()
	b, e := owned.Bytes(
		t.Context(),
		request.Absolute(join.Empty(s.URL, "/files/a.png")),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", string(b))
	assert.String(t, "/files/a.png", s.Last().URL.Path)
}

func TestAbsoluteLocatorKeepsItsParameters(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	owned := requester.New(locator.New("unused.example"))
	defer owned.Close()
	_, e := owned.Bytes(
		t.Context(),
		request.Absolute(join.Empty(s.URL, "/files/a.png?size=full")).
			WithParameter("sid", "bravo"),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "full", s.Last().URL.Query().Get("size"))
	assert.String(t, "bravo", s.Last().URL.Query().Get("sid"))
}
