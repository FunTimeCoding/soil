package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/types/team_query"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestTeamKeysWaitForFirstCall(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"data":[{"id":"1","name":"alfa"}]}`),
	)
	c := opsgenie.NewServer("bravo", "web.example", s.Listener.Addr().String())
	t.Cleanup(c.Close)
	c.TeamKey("alfa", "A")
	assert.Integer(t, 0, s.Count())
	assert.String(
		t,
		"A",
		c.TeamMap(t.Context()).Key(team_query.New().Name("alfa")),
	)
	assert.Integer(t, 1, s.Count())
}
