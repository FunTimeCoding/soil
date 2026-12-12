package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) journalEntries(
	x context.Context,
	objectType string,
	objectIdentifier int64,
	limit int32,
	offset int32,
) ([]*journal_entry.Entry, error) {
	if limit <= 0 {
		limit = constant.PageLimit
	}

	result, _, e := c.client.ExtrasAPI.
		ExtrasJournalEntriesList(x).
		AssignedObjectType([]string{objectType}).
		AssignedObjectId([]int64{objectIdentifier}).
		Ordering("-created").
		Limit(limit).
		Offset(offset).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return journal_entry.NewSlice(result.Results), nil
}
