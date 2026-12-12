package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) addJournalEntry(
	x context.Context,
	objectType string,
	objectIdentifier int64,
	kind string,
	comments string,
) (*journal_entry.Entry, error) {
	w := netbox.NewWritableJournalEntryRequest(
		objectIdentifier,
		objectType,
		comments,
	)

	if kind != "" {
		v, e := netbox.NewBulkJournalEntryRequestKindFromValue(kind)

		if e != nil {
			return nil, e
		}

		w.SetKind(*v)
	}

	result, _, e := c.client.ExtrasAPI.
		ExtrasJournalEntriesCreate(x).
		WritableJournalEntryRequest(*w).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return journal_entry.New(result), nil
}
