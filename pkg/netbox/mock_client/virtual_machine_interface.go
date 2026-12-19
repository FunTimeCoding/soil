package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineInterface(
	_ context.Context,
	_ *virtual_machine.Machine,
	name string,
) (*network.Interface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	i := netbox.NewVMInterfaceWithDefaults()
	i.SetName(name)

	return network.NewVirtual(i), nil
}
