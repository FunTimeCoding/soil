package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachinePrimaryAddress(
	_ context.Context,
	_ string,
	_ string,
) (*virtual_machine.Machine, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
