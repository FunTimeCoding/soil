package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceCables(
	x context.Context,
	device string,
) ([]*cable.Cable, error) {
	result, _, e := c.client.DcimAPI.DcimCablesList(x).Device(
		[]string{device},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cable.NewSlice(result.Results), nil
}
