package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"strings"
)

func (c *Client) DevicesByMatch(
	_ context.Context,
	s string,
) ([]*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	var result []*device.Device

	for _, d := range c.devices {
		if strings.Contains(d.Name, s) {
			result = append(result, d)
		}
	}

	return result, nil
}
