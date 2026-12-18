package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestAbsoluteRequesterSendsAnywhere(t *testing.T) {
	alfa := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	bravo := upstream_server.New(t, upstream_server.WithAnswer("bravo"))
	r := requester.NewAbsolute()
	t.Cleanup(r.Close)
	first, e := r.Bytes(
		t.Context(),
		request.Absolute(join.Empty(alfa.URL, "/items")),
	)
	assert.FatalOnError(t, e)
	second, e := r.Bytes(
		t.Context(),
		request.Absolute(join.Empty(bravo.URL, "/items")),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", string(first))
	assert.String(t, "bravo", string(second))
}

func TestAbsoluteQueryGoesOutAsGiven(t *testing.T) {
	s := upstream_server.New(t)
	r := requester.NewAbsolute()
	t.Cleanup(r.Close)

	for _, raw := range []string{
		"zulu=1&alfa=2",
		"name=alfa%20bravo",
		"flag",
		"alfa=1;bravo=2",
	} {
		_, e := r.Bytes(
			t.Context(),
			request.Absolute(join.Empty(s.URL, "/items?", raw)),
		)
		assert.FatalOnError(t, e)
		assert.String(t, raw, s.Last().URL.RawQuery)
	}
}

func TestAbsoluteParametersFollowQuery(t *testing.T) {
	s := upstream_server.New(t)
	r := requester.NewAbsolute()
	t.Cleanup(r.Close)
	_, e := r.Bytes(
		t.Context(),
		request.Absolute(join.Empty(s.URL, "/items?zulu=1&alfa=2")).
			WithParameter("sid", "bravo"),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "zulu=1&alfa=2&sid=bravo", s.Last().URL.RawQuery)
}

func TestAbsoluteRequesterRefusesPath(t *testing.T) {
	r := requester.NewAbsolute()
	t.Cleanup(r.Close)
	_, e := r.Bytes(t.Context(), request.Get("/items"))
	assert.True(t, unexpected.Is(e))
}
