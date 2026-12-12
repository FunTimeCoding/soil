package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
)

func (c *Client) CreateVirtualDisk(
	x context.Context,
	machine string,
	name string,
	size int32,
) (*virtual_disk.Disk, error) {
	m, e := c.VirtualMachine(x, machine)

	if e != nil {
		return nil, e
	}

	q := netbox.NewVirtualDiskRequest(name, size, m.Identifier)
	result, _, f := c.client.VirtualizationAPI.VirtualizationVirtualDisksCreate(
		x,
	).VirtualDiskRequest(*q).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return virtual_disk.New(result), nil
}
