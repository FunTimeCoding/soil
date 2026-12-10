package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
)

func (c *Client) UpdateJournalEntry(
	_ context.Context,
	_ int32,
	_ string,
	_ string,
) (*journal_entry.Entry, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
