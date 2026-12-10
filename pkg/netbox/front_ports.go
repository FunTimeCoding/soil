package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/front_port"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) FrontPorts(x context.Context) ([]*front_port.Port, error) {
	result, _, e := c.client.DcimAPI.DcimFrontPortsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return front_port.NewSlice(result.Results), nil
}
