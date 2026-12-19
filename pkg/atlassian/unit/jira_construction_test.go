package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/jira"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestJiraConstructionWaitsForFirstCall(t *testing.T) {
	s := upstream_server.New(t)
	c := jira.New(s.Listener.Addr().String(), "alfa", "bravo")
	t.Cleanup(c.Close)
	assert.Integer(t, 0, s.Opened())
	assert.Error(t, c.Reachable(t.Context()))
	assert.Integer(t, 1, s.Opened())
}
