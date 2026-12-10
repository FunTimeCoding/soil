package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) PowerPorts(x context.Context) ([]*power_port.Port, error) {
	result, _, e := c.client.DcimAPI.DcimPowerPortsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return power_port.NewSlice(result.Results), nil
}
