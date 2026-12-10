package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) CreateVirtualMachine(
	_ context.Context,
	_ string,
	_ *cluster.Cluster,
) (*virtual_machine.Machine, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
