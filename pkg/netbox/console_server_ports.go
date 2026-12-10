package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/console_server_port"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ConsoleServerPorts(x context.Context) ([]*console_server_port.Port, error) {
	result, _, e := c.client.DcimAPI.DcimConsoleServerPortsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return console_server_port.NewSlice(result.Results), nil
}
