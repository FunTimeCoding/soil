package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) CreateDeviceType(
	x context.Context,
	model string,
	m *manufacturer.Manufacturer,
) (*device_type.Type, error) {
	q := netbox.NewWritableDeviceTypeRequest(
		netbox.BriefManufacturerRequestAsBriefDeviceTypeRequestManufacturer(
			netbox.NewBriefManufacturerRequest(m.Name, m.Raw.Slug),
		),
		model,
		slug(model),
	)
	result, _, e := c.client.DcimAPI.DcimDeviceTypesCreate(x).WritableDeviceTypeRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.DeviceTypes = nil

	return device_type.New(result), nil
}
