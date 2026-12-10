package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
	"github.com/netbox-community/go-netbox/v4"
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

	q := netbox.NewVirtualDiskRequest(
		netbox.PatchedVirtualDiskRequestVirtualMachine{Int32: &m.Identifier},
		name,
		size,
	)
	result, _, f := c.client.VirtualizationAPI.VirtualizationVirtualDisksCreate(
		x,
	).VirtualDiskRequest(*q).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return virtual_disk.New(result), nil
}
