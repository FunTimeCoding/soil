package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"net"
)

func (c *Client) UpdateInterface(
	_ context.Context,
	_ *device.Device,
	_ string,
	_ netbox.BulkInterfaceRequestType,
	_ net.HardwareAddr,
) (*network.Interface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
