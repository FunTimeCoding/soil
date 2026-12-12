package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteJournalEntry(
	x context.Context,
	identifier int64,
) error {
	_, e := c.client.ExtrasAPI.
		ExtrasJournalEntriesDestroy(x, identifier).
		Execute()

	return refusal.Classify(e)
}
