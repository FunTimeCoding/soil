package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
)

func (c *Client) AddVirtualJournalEntry(
	x context.Context,
	machine string,
	kind string,
	comments string,
) (*journal_entry.Entry, error) {
	m, e := c.VirtualMachine(x, machine)

	if e != nil {
		return nil, e
	}

	return c.addJournalEntry(
		x,
		constant.VirtualMachineAddress,
		int64(m.Identifier),
		kind,
		comments,
	)
}
