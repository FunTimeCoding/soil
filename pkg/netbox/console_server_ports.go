package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/console_server_port"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ConsoleServerPorts(x context.Context) ([]*console_server_port.Port, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ConsoleServerPort, bool, error) {
			result, _, f := c.client.DcimAPI.DcimConsoleServerPortsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return console_server_port.NewSlice(rows), nil
}
