package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/unit/atlassian_tester"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestGetSendsBasicAuthToLocator(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{"total":3}`))
	c := atlassian_tester.New(t).Jira(s.URL)
	defer c.Close()
	var out map[string]int
	assert.FatalOnError(
		t,
		c.Get(
			t.Context(),
			c.Base().Copy().Base(constant.JiraBase).Path("search/jql").Set(
				constant.JiraQueryKey,
				"project = ALFA",
			).String(),
			&out,
		),
	)
	assert.Integer(t, 3, out["total"])
	r := s.Last()
	assert.String(t, "/rest/api/3/search/jql", r.URL.Path)
	assert.String(t, "project = ALFA", r.URL.Query().Get(constant.JiraQueryKey))
	user, password, okay := r.BasicAuth()
	assert.True(t, okay)
	assert.String(t, "alfa", user)
	assert.String(t, "bravo-token", password)
	assert.String(t, "application/json", r.Header.Get(webConstant.AcceptHeader))
}

func TestGetPathJoinsHost(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"issueLinkTypes":[]}`),
	)
	var out map[string]any
	assert.FatalOnError(
		t,
		atlassian_tester.New(t).Jira(s.URL).GetPath(
			t.Context(),
			constant.JiraLinkTypes,
			&out,
		),
	)
	assert.String(t, "/rest/api/2/issueLinkType", s.Last().URL.Path)
}

func TestRefusalIsNotReadAsAnswer(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusUnauthorized),
		upstream_server.WithAnswer(
			`{"errorMessages":["You are not authenticated."],"errors":{}}`,
		),
	)
	c := atlassian_tester.New(t).Jira(s.URL)
	defer c.Close()
	var out map[string]any
	e := c.Get(
		t.Context(),
		c.Base().Copy().Path("rest/api/2/issue/ALFA-1").String(),
		&out,
	)
	assert.True(t, unexpected.Is(e))
	assert.StringContains(
		t,
		"status: 401: You are not authenticated.",
		e.Error(),
	)
	assert.Count(t, 0, out)
}

func TestMissingIssueIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(
			`{"errorMessages":["Issue does not exist"],"errors":{}}`,
		),
	)
	c := atlassian_tester.New(t).Jira(s.URL)
	defer c.Close()
	_, e := c.Bytes(
		t.Context(),
		c.Base().Copy().Path("rest/api/3/issue/ALFA-99").String(),
	)
	assert.True(t, not_found.Is(e))
}

func TestCancelledCallerNeverReachesJira(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{}`))
	x, cancel := context.WithCancel(t.Context())
	cancel()
	var out map[string]any
	e := atlassian_tester.New(t).Jira(s.URL).GetPath(
		x,
		constant.JiraLinkTypes,
		&out,
	)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}

func TestBytesReturnsRawAnswer(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{"key":"ALFA-1"}`))
	c := atlassian_tester.New(t).Jira(s.URL)
	defer c.Close()
	b, e := c.Bytes(
		t.Context(),
		c.Base().Copy().Path("rest/api/3/issue/ALFA-1").String(),
	)
	assert.FatalOnError(t, e)
	assert.String(t, `{"key":"ALFA-1"}`, string(b))
}
