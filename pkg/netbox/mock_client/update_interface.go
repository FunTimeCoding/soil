package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/netbox-community/go-netbox/v4"
	"net"
)

func (c *Client) UpdateInterface(
	_ context.Context,
	_ *device.Device,
	_ string,
	_ netbox.InterfaceTypeValue,
	_ net.HardwareAddr,
) (*network.Interface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
