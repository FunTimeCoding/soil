package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	maintenanceClient "github.com/funtimecoding/soil/pkg/tool/gomaintlogd/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/claude_session"
	"testing"
)

func TestClientRoundTripsEntry(t *testing.T) {
	c := base.New(t).MaintenanceClient()
	x := t.Context()
	system := "worker1"
	created, e := c.PostEntry(
		x,
		client.PostEntryRequest{
			Action: "restart",
			Actor:  "alice",
			System: &system,
		},
	)
	assert.FatalOnError(t, e)
	assert.String(t, "restart", created.Action)
	assert.String(t, "session", created.ActorKind)
	assert.String(t, "alice", created.ActorName)
	listed, f := c.GetEntries(x, entry_filter.New().System(system))
	assert.FatalOnError(t, f)
	assert.Count(t, 1, listed)
	updated, g := c.UpdateEntry(
		x,
		created.Id,
		client.UpdateEntryRequest{Action: "reboot"},
	)
	assert.FatalOnError(t, g)
	assert.String(t, "reboot", updated.Action)
	assert.FatalOnError(t, c.DeleteEntry(x, created.Id))
	status, h := c.GetStatus(x)
	assert.FatalOnError(t, h)
	assert.Integer(t, 0, status.TotalEntries)
}

func TestSessionClientEntryRecordsSessionOverDeclared(t *testing.T) {
	s := base.New(t)
	c := maintenanceClient.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.ContextServer.Port),
		claude_session.New(
			"Kilo",
			bearer.New(generativeConstant.ModelContextTestToken),
		),
	)
	t.Cleanup(c.Close)
	created, e := c.PostEntry(
		t.Context(),
		client.PostEntryRequest{Action: "restart", Actor: "alice"},
	)
	assert.FatalOnError(t, e)
	assert.String(t, "session", created.ActorKind)
	assert.String(t, "Kilo", created.ActorName)
}

func TestClientClassifiesRefusals(t *testing.T) {
	c := base.New(t).MaintenanceClient()
	x := t.Context()
	assert.True(t, not_found.Is(c.DeleteEntry(x, 9999)))
	_, e := c.UpdateEntry(x, 9999, client.UpdateEntryRequest{Action: "x"})
	assert.True(t, not_found.Is(e))
	_, f := c.PostEntry(x, client.PostEntryRequest{Actor: "alice"})
	assert.True(t, validation.Is(f))
}
