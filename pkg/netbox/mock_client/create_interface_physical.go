package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"net"
)

func (c *Client) CreateInterfacePhysical(
	_ context.Context,
	_ *device.Device,
	_ string,
	_ netbox.BulkInterfaceRequestType,
	_ net.HardwareAddr,
) (*network.Interface, error) {
	return nil, c.Failure
}
