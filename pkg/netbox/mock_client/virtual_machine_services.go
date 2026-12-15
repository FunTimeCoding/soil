package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) VirtualMachineServices(
	_ context.Context,
	machine string,
) ([]*service.Service, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.parentServices(constant.VirtualMachineObject, machine), nil
}
