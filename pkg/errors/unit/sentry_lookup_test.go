package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry/types/issue_query"
	"github.com/funtimecoding/soil/pkg/errors/unit/sentry_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestMissingShortIssueIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(
			`{"detail":"The requested resource does not exist"}`,
		),
	)
	_, e := sentry_tester.New(t).Client(s.URL).Issue(
		t.Context(),
		issue_query.New().Organization("alfa").Short("BRAVO-99"),
	)
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		"/api/0/organizations/alfa/shortids/BRAVO-99/",
		s.Last().URL.Path,
	)
}

func TestEventReadsByProjectAndIdentifier(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"id":"7","eventID":"charlie"}`),
	)
	v, e := sentry_tester.New(t).Client(s.URL).Event(
		t.Context(),
		"alfa",
		"bravo",
		"charlie",
	)
	assert.NoError(t, e)
	assert.String(t, "charlie", v.EventIdentifier)
	assert.String(
		t,
		"/api/0/projects/alfa/bravo/events/charlie/",
		s.Last().URL.Path,
	)
}
