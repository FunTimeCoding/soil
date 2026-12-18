package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/web/digest_server"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/digest"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"net/http"
	"testing"
)

func TestDigestAnswersChallenge(t *testing.T) {
	s := digest_server.New(t, "alfa", "bravo")
	body, e := requester_tester.New(t, s.URL).
		WithAuthorizer(digest.New("alfa", "bravo")).
		Bytes(
			t.Context(),
			request.New(http.MethodPost, "/control?item=1").
				WithBody("text/xml", []byte("<envelope/>")),
		)
	assert.FatalOnError(t, e)
	assert.String(t, "answered", string(body))
	assert.Integer(t, 1, s.Challenges())
	assert.Integer(t, 2, s.Count())
}

func TestDigestReusesChallenge(t *testing.T) {
	s := digest_server.New(t, "alfa", "bravo")
	r := requester_tester.New(t, s.URL).
		WithAuthorizer(digest.New("alfa", "bravo"))
	_, e := r.Bytes(t.Context(), request.Get("/items"))
	assert.FatalOnError(t, e)
	_, e = r.Bytes(t.Context(), request.Get("/items"))
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, s.Challenges())
	assert.Integer(t, 3, s.Count())
}

func TestDigestAnswersStaleNonce(t *testing.T) {
	s := digest_server.New(t, "alfa", "bravo")
	r := requester_tester.New(t, s.URL).
		WithAuthorizer(digest.New("alfa", "bravo"))
	_, e := r.Bytes(t.Context(), request.Get("/items"))
	assert.FatalOnError(t, e)
	s.Rotate()
	_, e = r.Bytes(t.Context(), request.Get("/items"))
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, s.Challenges())
	assert.Integer(t, 4, s.Count())
}

func TestDigestWrongPasswordIsRefusedOnce(t *testing.T) {
	s := digest_server.New(t, "alfa", "bravo")
	_, e := requester_tester.New(t, s.URL).
		WithAuthorizer(digest.New("alfa", "charlie")).
		Bytes(t.Context(), request.Get("/items"))
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "status: 401", e.Error())
	assert.Integer(t, 2, s.Count())
}
