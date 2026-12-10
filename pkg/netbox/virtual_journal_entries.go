package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
)

func (c *Client) VirtualJournalEntries(
	x context.Context,
	machine string,
	limit int32,
	offset int32,
) ([]*journal_entry.Entry, error) {
	m, e := c.VirtualMachine(x, machine)

	if e != nil {
		return nil, e
	}

	return c.journalEntries(
		x,
		constant.VirtualMachineAddress,
		m.Identifier,
		limit,
		offset,
	)
}
