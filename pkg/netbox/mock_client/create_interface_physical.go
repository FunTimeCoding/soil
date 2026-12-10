package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/netbox-community/go-netbox/v4"
	"net"
)

func (c *Client) CreateInterfacePhysical(
	_ context.Context,
	_ *device.Device,
	_ string,
	_ netbox.InterfaceTypeValue,
	_ net.HardwareAddr,
) (*network.Interface, error) {
	return nil, c.Failure
}
