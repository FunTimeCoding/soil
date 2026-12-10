package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/rear_port"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RearPorts(x context.Context) ([]*rear_port.Port, error) {
	result, _, e := c.client.DcimAPI.DcimRearPortsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return rear_port.NewSlice(result.Results), nil
}
