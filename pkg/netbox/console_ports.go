package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/console_port"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ConsolePorts(x context.Context) ([]*console_port.Port, error) {
	result, _, e := c.client.DcimAPI.DcimConsolePortsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return console_port.NewSlice(result.Results), nil
}
