package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
)

func (c *Client) DeviceJournalEntries(
	x context.Context,
	device string,
	limit int32,
	offset int32,
) ([]*journal_entry.Entry, error) {
	d, e := c.Device(x, device)

	if e != nil {
		return nil, e
	}

	return c.journalEntries(
		x,
		constant.DeviceAddress,
		d.Identifier,
		limit,
		offset,
	)
}
