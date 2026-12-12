package mock_client

import "github.com/funtimecoding/soil/pkg/netbox/constant"

func (c *Client) parentName(
	parentType string,
	identifier int64,
) string {
	if parentType == constant.DeviceObject {
		for _, d := range c.devices {
			if d.Identifier == identifier {
				return d.Name
			}
		}
	}

	if parentType == constant.VirtualMachineObject {
		for _, m := range c.machines {
			if m.Identifier == identifier {
				return m.Name
			}
		}
	}

	return ""
}
