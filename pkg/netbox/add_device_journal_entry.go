package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
)

func (c *Client) AddDeviceJournalEntry(
	x context.Context,
	device string,
	kind string,
	comments string,
) (*journal_entry.Entry, error) {
	d, e := c.Device(x, device)

	if e != nil {
		return nil, e
	}

	return c.addJournalEntry(
		x,
		constant.DeviceAddress,
		int64(d.Identifier),
		kind,
		comments,
	)
}
