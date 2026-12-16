package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) ListVirtualMachines(x context.Context) ([]*client.VirtualMachine, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.MachineListHook != nil {
		defer c.MachineListHook()
	}

	return c.VirtualMachineList, c.Failure
}
