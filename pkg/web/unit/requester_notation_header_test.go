package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestNotationHeaderDecodesAndKeepsHeader(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"name":"alfa"}`),
		upstream_server.WithHeader(
			http.Header{
				constant.LinkHeader: {`<https://bravo.example/>; rel="next"`},
			},
		),
	)
	var out requester_tester.Named
	h, e := requester_tester.New(t, s.URL).NotationHeader(
		t.Context(),
		request.Get("/items"),
		&out,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", out.Name)
	assert.String(
		t,
		`<https://bravo.example/>; rel="next"`,
		h.Get(constant.LinkHeader),
	)
}

func TestNotationHeaderRefusesAnswerThatIsNotNotation(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("<html>"))
	var out requester_tester.Named
	h, e := requester_tester.New(t, s.URL).NotationHeader(
		t.Context(),
		request.Get("/items"),
		&out,
	)
	assert.True(t, unexpected.Is(e))
	assert.Nil(t, h)
}
