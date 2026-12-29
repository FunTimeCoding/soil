package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestUpstreamAnswersInTurnAndRepeatsLast(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("alfa", "bravo"))
	r := requester_tester.New(t, s.URL)
	var answers []string

	for range 3 {
		b, e := r.Bytes(t.Context(), request.Get("/charlie"))
		assert.NoError(t, e)
		answers = append(answers, string(b))
	}

	assert.Strings(t, []string{"alfa", "bravo", "bravo"}, answers)
}

func TestUpstreamKeepsEveryRequestAndBody(t *testing.T) {
	s := upstream_server.New(t)
	r := requester_tester.New(t, s.URL)
	_, e := r.Bytes(
		t.Context(),
		request.New(http.MethodPost, "/delta").
			WithBody(constant.Text, []byte("hotel")),
	)
	assert.NoError(t, e)
	_, f := r.Bytes(
		t.Context(),
		request.New(http.MethodPost, "/foxtrot").
			WithBody(constant.Text, []byte("golf")),
	)
	assert.NoError(t, f)
	assert.String(t, "/delta", s.Request(0).URL.Path)
	assert.String(t, "hotel", s.Body(0))
	assert.String(t, "/foxtrot", s.Request(1).URL.Path)
	assert.String(t, "golf", s.Body(1))
	assert.String(t, "golf", s.LastBody())
	assert.String(t, "golf", s.LastBody())
}
