package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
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
	listed, f := c.GetEntries(x, &client.GetEntriesParams{System: &system})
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

func TestClientClassifiesRefusals(t *testing.T) {
	c := base.New(t).MaintenanceClient()
	x := t.Context()
	assert.True(t, not_found.Is(c.DeleteEntry(x, 9999)))
	_, e := c.UpdateEntry(x, 9999, client.UpdateEntryRequest{Action: "x"})
	assert.True(t, not_found.Is(e))
	_, f := c.PostEntry(x, client.PostEntryRequest{Actor: "alice"})
	assert.True(t, validation.Is(f))
}
