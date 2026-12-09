package unit

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/detail_error"
	"testing"
)

func TestClientReadsProject(t *testing.T) {
	j := mock_client.New(t)
	j.AddProject(&jira.Project{Key: "ALFA", Name: "Alfa Operations"})
	p, e := client_tester.New(t).Client(j).GetProject(t.Context(), "ALFA")
	assert.FatalOnError(t, e)
	assert.String(t, "ALFA", p.Key)
	assert.String(t, "Alfa Operations", p.Name)
}

func TestClientSeesUnknownProjectAsNotFound(t *testing.T) {
	_, e := client_tester.New(t).Client(mock_client.New(t)).GetProject(
		t.Context(),
		"BRAVO",
	)
	assert.True(t, not_found.Is(e))
}

func TestClientReadsBody(t *testing.T) {
	spaces, e := client_tester.New(t).Client(mock_client.New(t)).ListSpaces(
		context.Background(),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, spaces)
}

func TestClientAcceptsNoContent(t *testing.T) {
	assert.FatalOnError(
		t,
		client_tester.New(t).Client(mock_client.New(t)).TransitionIssue(
			context.Background(),
			"ALFA-1",
			"bravo",
		),
	)
}

func TestClientRefusesFailedWrite(t *testing.T) {
	j := mock_client.New(t)
	j.Fail(j.Transition, detail_error.New("Transition is not valid", "400"))
	e := client_tester.New(t).Client(j).TransitionIssue(
		context.Background(),
		"ALFA-1",
		"bravo",
	)
	assert.Error(t, e)
	assert.StringContains(t, "Transition is not valid", e.Error())
}
