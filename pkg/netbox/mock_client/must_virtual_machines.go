package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) MustVirtualMachines(x context.Context) []*virtual_machine.Machine {
	result, e := c.VirtualMachines(x)
	errors.PanicOnError(e)

	return result
}
