package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) RemoveTag(
	x context.Context,
	deviceName string,
	tag string,
) (*device.Device, error) {
	d, e := c.Device(x, deviceName)

	if e != nil {
		return nil, e
	}

	if c.verbose {
		console.Format("remove tag device: %+v\n", d)
		console.Format("remove tag raw device: %+v\n", d.Raw)
	}

	d.RemoveTag(tag)
	w := devicePatch(d)
	tags, f := c.tagsNestedRequest(x, d.Tags)

	if f != nil {
		return nil, f
	}

	w.SetTags(tags)

	return c.updateDevice(x, d, w)
}
