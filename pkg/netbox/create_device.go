package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) CreateDevice(
	x context.Context,
	name string,
	o *device_role.Role,
	tags []string,
	y *device_type.Type,
	s *site.Site,
	n *tenant.Tenant,
) (*device.Device, error) {
	q := netbox.NewWritableDeviceRequest(
		y.Identifier,
		o.Identifier,
		s.Identifier,
	)

	if n != nil {
		q.SetTenant(n.Identifier)
	}

	q.SetName(name)

	if len(tags) > 0 {
		nested, e := c.tagsNestedRequest(x, tags)

		if e != nil {
			return nil, e
		}

		q.SetTags(nested)
	}

	q.SetStatus(constant.DeviceActiveStatus)
	result, _, e := c.client.DcimAPI.DcimDevicesCreate(x).WritableDeviceRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return device.New(result), nil
}
