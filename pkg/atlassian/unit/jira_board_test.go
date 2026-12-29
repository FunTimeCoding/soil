package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
	"github.com/funtimecoding/soil/pkg/atlassian/unit/atlassian_tester"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestBoardReadByIdentifier(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"id":7,"name":"Alfa"}`),
	)
	b, e := atlassian_tester.New(t).JiraClient(s.URL).Board(
		t.Context(),
		board_query.New().Identifier(7),
	)
	assert.NoError(t, e)
	assert.String(t, "Alfa", b.Name)
	assert.String(t, "/rest/agile/1.0/board/7", s.Last().URL.Path)
}

func TestBoardWithoutCriterionIsRefusedBeforeRequest(t *testing.T) {
	s := upstream_server.New(t)
	_, e := atlassian_tester.New(t).JiraClient(s.URL).Board(
		t.Context(),
		board_query.New(),
	)
	assert.True(t, validation.Is(e))
	assert.Integer(t, 0, s.Count())
}

func TestBoardFoundOnLaterPage(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"isLast":false,"values":[{"id":7,"name":"Alfa Bravo"}]}`,
			`{"isLast":true,"values":[{"id":8,"name":"Alfa"}]}`,
		),
	)
	b, e := atlassian_tester.New(t).JiraClient(s.URL).Board(
		t.Context(),
		board_query.New().Name("Alfa"),
	)
	assert.NoError(t, e)
	assert.Integer(t, 8, b.ID)
	assert.String(t, "1", s.Last().URL.Query().Get("startAt"))
}

func TestBoardNameHeldTwiceIsAmbiguous(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"isLast":true,"values":[{"id":7,"name":"Alfa"},{"id":9,"name":"Alfa"}]}`,
		),
	)
	_, e := atlassian_tester.New(t).JiraClient(s.URL).Board(
		t.Context(),
		board_query.New().Name("Alfa"),
	)
	assert.True(t, ambiguous.Is(e))
}

func TestBoardMissingFromListIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"isLast":true,"values":[]}`),
	)
	_, e := atlassian_tester.New(t).JiraClient(s.URL).Board(
		t.Context(),
		board_query.New().Name("Alfa"),
	)
	assert.True(t, not_found.Is(e))
	assert.String(t, "Alfa", s.Last().URL.Query().Get("name"))
}
